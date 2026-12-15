#!/bin/bash
# Asks Microsoft Office, through AppleScript, for what docslice asks LibreOffice for, and writes what happened.
#   ./try.sh                                     the files in files/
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
		local pages=""
		command -v pdfinfo >/dev/null && [[ "$made" == *.pdf ]] && pages=", $(pdfinfo "$made" 2>/dev/null | awk '/^Pages:/{print $2}') pages"
		result="$result; made $(basename "$made") ($(stat -f %z "$made") bytes$pages)"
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

# Each request is tried on the file where it is (outside), then on a copy in Office's own folder (inside). A failure
# says whether opening or saving failed. Paths are turned into files outside the tell block: inside it the app reads
# `POSIX file` its own way.
slides() { # src pdf opening saving
	ask "PowerPoint, open by $3, save to $4" "$2" "$1" "$2" "$3" "$4" <<'EOF'
on run {src, made, opening, saving}
	set srcText to (POSIX file src) as text
	set madeFile to POSIX file made
	set madeText to madeFile as text
	set srcAlias to missing value
	if opening is "alias" then set srcAlias to (POSIX file src) as alias
	if opening is "the shell" then do shell script "open -a 'Microsoft PowerPoint' " & quoted form of src
	tell application "Microsoft PowerPoint"
		try
			if opening is "posix path" then
				open src
			else if opening is "alias" then
				open srcAlias
			else if opening is "hfs text" then
				open srcText
			else
				repeat 30 times
					if (count of presentations) > 0 then exit repeat
					delay 1
				end repeat
			end if
			set deck to active presentation
		on error what number n
			error "OPEN: " & what & " (" & n & ")"
		end try
		try
			if saving is "posix file" then
				save deck in madeFile as save as PDF
			else if saving is "hfs text" then
				save deck in madeText as save as PDF
			else
				save deck in made as save as PDF
			end if
		on error what number n
			close deck saving no
			error "SAVE: " & what & " (" & n & ")"
		end try
		close deck saving no
	end tell
end run
EOF
}

# every way to open, and for one that opens, every way to save, until a PDF is made
slidesAnyWay() { # src pdf
	local opening saving
	for opening in "posix path" "alias" "hfs text" "the shell"; do
		for saving in "posix path" "posix file" "hfs text"; do
			slides "$1" "$2" "$opening" "$saving" && return 0
			grep -q "OPEN:" "$out/last.txt" && break
		done
	done
	return 1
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
	local src="$1" to="$2" first='chart object 1 of worksheet 1 of book'
	mkdir -p "$to"
	excel "count" "$src" "$to/none" 'set said to "sheets: " & (count of sheets of book) & ", worksheets: " & (count of worksheets of book)
			repeat with n from 1 to (count of worksheets of book)
				set said to said & "; worksheet " & n & ": " & (count of chart objects of worksheet n of book) & " charts"
			end repeat'
	excel "count chart sheets" "$src" "$to/none" 'set said to "chart sheets: " & (count of chart sheets of book)'
	excel "picture of a chart object" "$src" "$to/a.png" "save as picture ($first) picture type save as PNG file file name made"
	excel "picture of its chart" "$src" "$to/b.png" "save as picture (chart of $first) picture type save as PNG file file name made"
	excel "picture of its chart, hfs text" "$src" "$to/c.png" "save as picture (chart of $first) picture type save as PNG file file name madeText"
	excel "picture of its chart, no type" "$src" "$to/d.png" "save as picture (chart of $first) file name made"
	excel "the workbook as a PDF" "$src" "$to/book.pdf" 'save workbook as book filename made file format PDF file format'
	excel "the workbook as a PDF, hfs text" "$src" "$to/book-hfs.pdf" 'save workbook as book filename madeText file format PDF file format'
	excel "the first sheet as a PDF" "$src" "$to/sheet.pdf" 'save as (worksheet 1 of book) filename made file format PDF file format'
}

# An EMF is put on an empty slide and the slide saved as a PDF, as docslice has LibreOffice do with a drawing.
metafile() { # emf pdf how
	ask "PowerPoint, an EMF on a slide, $3" "$2" "$1" "$2" "$3" <<'EOF'
on run {src, made, how}
	set srcText to (POSIX file src) as text
	tell application "Microsoft PowerPoint"
		set deck to make new presentation
		set page to make new slide at end of deck
		if how is "posix path" then
			make new picture at page with properties {file name:src}
		else
			make new picture at page with properties {file name:srcText}
		end if
		save deck in made as save as PDF
		close deck saving no
	end tell
end run
EOF
}

[ $# -eq 0 ] && set -- "$(dirname "$0")"/files/*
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
		say " outside Office's folder:"
		slidesAnyWay "$outside" "$out/outside-$stem.pdf"
		say " inside Office's folder:"
		slidesAnyWay "$copied" "$inside/$stem.pdf"
		say " again, the app already open:"
		slidesAnyWay "$copied" "$inside/$stem-again.pdf"
		;;
	docx)
		say " outside Office's folder:"
		document "$outside" "$out/outside-$stem.pdf"
		say " inside Office's folder:"
		document "$copied" "$inside/$stem.pdf"
		;;
	xlsx | xlsm)
		say " outside Office's folder:"
		workbook "$outside" "$out/outside-$stem-made"
		say " inside Office's folder:"
		workbook "$copied" "$inside/$stem-made"
		;;
	emf)
		say " inside Office's folder:"
		metafile "$copied" "$inside/$stem.pdf" "posix path" || metafile "$copied" "$inside/$stem.pdf" "hfs text"
		;;
	*) say "  not a .pptx, .docx, .xlsx, .xlsm or .emf: left alone" ;;
	esac
	say ""
done

cp -R "$inside" "$out/inside" 2>/dev/null
say "The report is $report; what was made inside Office's folder is copied to $out/inside."
