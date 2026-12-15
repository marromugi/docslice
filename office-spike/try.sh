#!/bin/bash
# Asks Microsoft Office, through AppleScript, for what docslice asks LibreOffice for, and writes what happened.
#   ./try.sh                                     files/picture.emf: what is still not answered
#   ./try.sh deck.pptx letter.docx book.xlsx [picture.emf]
# Everything it makes is in ~/docslice-office-spike and in Office's own folder (see SPIKE.md).
set -u

out="$HOME/docslice-office-spike"
inside="$HOME/Library/Group Containers/UBF8T346G9.Office/docslice-spike"
report="$out/report.txt"
limit=120 # seconds one request may take; a dialog waiting for a click ends here

mkdir -p "$out" "$inside" || exit 1
: >"$report"
say() { echo "$*" | tee -a "$report"; }

# pages <pdf>: how many pages, and the first words of each, as macOS reads the PDF.
pages() {
	osascript -l JavaScript - "$1" <<'EOF' 2>/dev/null
ObjC.import('Quartz')
function run(argv) {
	const doc = $.PDFDocument.alloc.initWithURL($.NSURL.fileURLWithPath(argv[0]))
	const said = [doc.pageCount + ' pages']
	for (let i = 0; i < doc.pageCount && i < 8; i++) {
		const text = ObjC.unwrap(doc.pageAtIndex(i).string) || ''
		said.push('p' + (i + 1) + ' "' + text.replace(/\s+/g, ' ').trim().slice(0, 24) + '"')
	}
	return said.join(', ')
}
EOF
}

# ask <label> <made file> <osascript arguments...>: the script comes on stdin.
ask() {
	local label="$1" made="$2"
	shift 2
	local script start code
	script="$(cat)"
	rm -f "$made"
	start=$(date +%s)
	echo "$script" | perl -e 'alarm shift; exec @ARGV' "$limit" osascript - "$@" >"$out/last.txt" 2>&1
	code=$?
	local took=$(($(date +%s) - start)) result
	case $code in
	0) result="ok" ;;
	142) result="STOPPED after ${limit}s (a dialog is likely waiting in the app)" ;;
	*) result="FAILED ($code): $(tr '\n' ' ' <"$out/last.txt")" ;;
	esac
	if [ -s "$made" ]; then
		result="$result; made $(basename "$made") ($(stat -f %z "$made") bytes)"
		[[ "$made" == *.pdf ]] && result="$result: $(pages "$made")"
	else
		result="$result; NOTHING MADE"
	fi
	say "  [$label] ${took}s: $result"
	[ $code -eq 0 ] && [ -s "$out/last.txt" ] && say "      it said: $(tr '\n' ' ' <"$out/last.txt")"
	[ $code -eq 0 ] && [ -s "$made" ]
}

version() {
	local app="/Applications/$1.app"
	if [ -d "$app" ]; then
		say "$1: $(defaults read "$app/Contents/Info" CFBundleShortVersionString 2>/dev/null)"
	else
		say "$1: NOT INSTALLED"
	fi
}

say "macOS $(sw_vers -productVersion), $(date)"
version "Microsoft PowerPoint"
version "Microsoft Word"
version "Microsoft Excel"
say ""

# PowerPoint answers a save without an error and no PDF is where it was asked for. Each way is tried, the file waited
# for, and then anything PowerPoint wrote anywhere it can write is looked for.
own="$HOME/Library/Containers/com.microsoft.Powerpoint"

slides() { # label src made touching saving
	touch "$out/mark"
	sleep 1
	ask "PowerPoint, $1" "$3" "$2" "$3" "$4" "$5" <<'EOF'
on run {src, made, touching, saving}
	if touching is "yes" then do shell script "touch " & quoted form of made
	set target to made
	if saving is "posix file" then set target to POSIX file made
	if saving is "hfs text" then set target to (POSIX file made) as text
	set nowAt to "not known"
	tell application "Microsoft PowerPoint"
		open src
		set deck to active presentation
		try
			save deck in target as save as PDF
		on error what number n
			close deck saving no
			error "SAVE: " & what & " (" & n & ")"
		end try
		try
			set nowAt to (full name of deck) as text
		end try
	end tell
	set waited to 0
	repeat 15 times
		try
			do shell script "test -s " & quoted form of made
			exit repeat
		end try
		delay 1
		set waited to waited + 1
	end repeat
	tell application "Microsoft PowerPoint" to close deck saving no
	return "waited " & waited & "s; the deck is now " & nowAt
end run
EOF
	local code=$? new
	new="$(find "$own" "$(dirname "$inside")" "$out" -type f -size +0 -newer "$out/mark" \( -name '*.pdf' -o -name '*spike*' -o -name '*deck*' \) 2>/dev/null | head -4 | tr '\n' ' ')"
	[ -n "$new" ] && say "      written since: $new"
	return $code
}

slidesEveryWay() { # src stem
	slides "an empty file there, posix file" "$1" "$out/$2-a.pdf" yes "posix file"
	slides "an empty file there, hfs text" "$1" "$out/$2-b.pdf" yes "hfs text"
	slides "an empty file there, posix path" "$1" "$out/$2-c.pdf" yes "posix path"
	slides "a bare name" "$1" "docslice-spike-$2-d.pdf" no "posix path"
	slides "PowerPoint's own folder, posix file" "$1" "$own/Data/Documents/docslice-spike-$2-e.pdf" no "posix file"
	slides "PowerPoint's own folder, hfs text" "$1" "$own/Data/Documents/docslice-spike-$2-f.pdf" no "hfs text"
	slides "Office's folder, an empty file there, posix file" "$1" "$inside/$2-g.pdf" yes "posix file"
}

document() { # src pdf
	ask "Word" "$2" "$1" "$2" <<'EOF'
on run {src, made}
	tell application "Microsoft Word"
		open (POSIX file src)
		set doc to active document
		save as doc file name made file format format PDF
		close doc saving no
	end tell
end run
EOF
}

# excel <label> <src> <made> <what to do with `book`>: `made`, `madeText` (the same as HFS text) and `said` (what the
# report gets) are at hand. Each is a script of its own, so a word Excel does not know fails that one only.
excel() {
	local label="$1" src="$2" made="$3" body="$4"
	ask "Excel, $label" "$made" "$src" "$made" <<EOF
on run {src, made}
	set srcFile to POSIX file src
	set madeText to (POSIX file made) as text
	set said to ""
	tell application "Microsoft Excel"
		try
			try
				open srcFile
			on error
				open workbook workbook file name src
			end try
			set book to active workbook
		on error what number n
			error "OPEN: " & what & " (" & n & ")"
		end try
		try
			$body
		on error what number n
			close book saving no
			error "DO: " & what & " (" & n & ")"
		end try
		close book saving no
	end tell
	return said
end run
EOF
}

workbook() { # src folder
	local src="$1" to="$2"
	mkdir -p "$to"
	excel "count" "$src" "$to/none" 'set said to "sheets: " & (count of sheets of book) & ", worksheets: " & (count of worksheets of book) & ", chart sheets: " & (count of chart sheets of book)'
	excel "the workbook as a PDF" "$src" "$to/book.pdf" 'save workbook as book filename made file format PDF file format'
}

# An EMF is put on an empty slide and the slide saved as a PDF, as docslice has LibreOffice do with a drawing.
# metafile <emf> <pdf> <fitting>: with fitting "yes" the slide is made the picture's size and the picture put at its
# corner, which is what a picture cut from the page needs. That part uses words not yet seen to work, so it is a run
# of its own.
metafile() { # emf pdf fitting
	ask "PowerPoint, an EMF on a slide, fitting $3" "$2" "$1" "$2" "$3" <<'EOF'
on run {src, made, fitting}
	do shell script "touch " & quoted form of made
	set target to POSIX file made
	tell application "Microsoft PowerPoint"
		set deck to make new presentation
		set page to make new slide at end of deck
		set drawn to make new picture at page with properties {file name:src}
		set said to "shapes on the slide: " & (count of shapes of page)
		if fitting is "yes" then
			set wide to width of drawn
			set high to height of drawn
			set slide width of page setup of deck to wide
			set slide height of page setup of deck to high
			set left position of drawn to 0
			set top of drawn to 0
			set said to said & "; the picture is " & wide & " by " & high & " points; the slide is " & (slide width of page setup of deck) & " by " & (slide height of page setup of deck)
		end if
		try
			save deck in target as save as PDF
		on error what number n
			close deck saving no
			error "SAVE: " & what & " (" & n & ")"
		end try
	end tell
	repeat 30 times
		try
			do shell script "test -s " & quoted form of made
			exit repeat
		end try
		delay 1
	end repeat
	tell application "Microsoft PowerPoint" to close deck saving no
	return said
end run
EOF
}

[ $# -eq 0 ] && set -- "$(dirname "$0")"/files/picture.emf # what is still not answered; name files to try others
for file in "$@"; do
	[ -f "$file" ] || { say "$file: no such file"; continue; }
	name="$(basename "$file")"
	stem="${name%.*}"
	ext="$(echo "${name##*.}" | tr 'A-Z' 'a-z')"
	outside="$out/outside-$name"
	copied="$inside/$name"
	cp "$file" "$outside" && cp "$file" "$copied" || { say "$file: could not be copied"; continue; }
	say "$name"
	case "$ext" in
	pptx)
		slidesEveryWay "$outside" "$stem"
		;;
	docx)
		say " outside Office's folder:"
		document "$outside" "$out/outside-$stem.pdf"
		;;
	xlsx | xlsm)
		say " outside Office's folder:"
		workbook "$outside" "$out/outside-$stem-made"
		;;
	emf)
		metafile "$outside" "$out/$stem-as-placed.pdf" no
		metafile "$outside" "$out/$stem-fitting.pdf" yes
		say "  Open the PDFs in $out and look: is the picture there, whole, with its text?"
		;;
	*) say "  not a .pptx, .docx, .xlsx, .xlsm or .emf: left alone" ;;
	esac
	say ""
done

cp -R "$inside" "$out/inside" 2>/dev/null
say "The report is $report; what was made inside Office's folder is copied to $out/inside."
