#!/bin/bash
# Asks Microsoft Office, through AppleScript, for what docslice asks LibreOffice for, and writes what happened.
#   ./try.sh                                     the files in samples/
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

# Each request is tried on the file where it is (outside), then on a copy in Office's own folder (inside), and with
# the place to save written each way AppleScript takes one. The first that makes the file is the answer.
slides() { # src pdf how
	ask "PowerPoint, $3" "$2" "$1" "$2" "$3" <<'EOF'
on run {src, made, how}
	tell application "Microsoft PowerPoint"
		open (POSIX file src)
		set deck to active presentation
		if how is "posix file" then
			save deck in (POSIX file made) as save as PDF
		else if how is "hfs text" then
			save deck in ((POSIX file made) as text) as save as PDF
		else
			save deck in made as save as PDF
		end if
		close deck saving no
	end tell
end run
EOF
}

document() { # src pdf how
	ask "Word, $3" "$2" "$1" "$2" "$3" <<'EOF'
on run {src, made, how}
	tell application "Microsoft Word"
		open (POSIX file src)
		set doc to active document
		if how is "posix path" then
			save as doc file name made file format format PDF
		else
			save as doc file name ((POSIX file made) as text) file format format PDF
		end if
		close doc saving no
	end tell
end run
EOF
}

# Counts what holds charts, then saves each chart as a PNG named <sheet number>-<chart number>.png.
charts() { # src folder how
	mkdir -p "$2"
	ask "Excel, $3" "$2/1-1.png" "$1" "$2" "$3" <<'EOF'
on run {src, folder, how}
	set said to ""
	tell application "Microsoft Excel"
		open (POSIX file src)
		set book to active workbook
		set said to "worksheets: " & (count of worksheets of book)
		try
			set said to said & ", chart sheets: " & (count of chart sheets of book)
		on error what
			set said to said & ", chart sheets: cannot count (" & what & ")"
		end try
		set n to 0
		repeat with s in worksheets of book
			set n to n + 1
			set k to 0
			repeat with c in chart objects of s
				set k to k + 1
				set made to folder & "/" & n & "-" & k & ".png"
				if how is "chart object" then
					save as picture c picture type save as PNG file file name made
				else if how is "chart" then
					save as picture (chart of c) picture type save as PNG file file name made
				else
					save as picture (chart of c) picture type save as PNG file file name ((POSIX file made) as text)
				end if
			end repeat
			set said to said & "; sheet " & n & ": " & k & " charts"
		end repeat
		close book saving no
	end tell
	return said
end run
EOF
	say "      $(tr '\n' ' ' <"$out/last.txt")"
}

# An EMF is put on an empty slide and the slide saved as a PDF, as docslice has LibreOffice do with a drawing.
metafile() { # emf pdf
	ask "PowerPoint, an EMF on a slide" "$2" "$1" "$2" <<'EOF'
on run {src, made}
	tell application "Microsoft PowerPoint"
		set deck to make new presentation
		set page to make new slide at end of deck with properties {layout:slide layout blank}
		make new picture at page with properties {file name:src, top:0, left:0}
		save deck in made as save as PDF
		close deck saving no
	end tell
end run
EOF
}

[ $# -eq 0 ] && set -- "$(dirname "$0")"/samples/*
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
		for how in "posix path" "posix file" "hfs text"; do slides "$outside" "$out/outside-$stem.pdf" "$how" && break; done
		say " inside Office's folder:"
		for how in "posix path" "posix file" "hfs text"; do slides "$copied" "$inside/$stem.pdf" "$how" && break; done
		say " again, the app already open:"
		slides "$copied" "$inside/$stem-again.pdf" "posix path"
		;;
	docx)
		say " outside Office's folder:"
		for how in "posix path" "hfs text"; do document "$outside" "$out/outside-$stem.pdf" "$how" && break; done
		say " inside Office's folder:"
		for how in "posix path" "hfs text"; do document "$copied" "$inside/$stem.pdf" "$how" && break; done
		say " again, the app already open:"
		document "$copied" "$inside/$stem-again.pdf" "posix path"
		;;
	xlsx | xlsm)
		say " outside Office's folder:"
		for how in "chart object" "chart" "chart, hfs text"; do charts "$outside" "$out/outside-$stem-charts" "$how" && break; done
		say " inside Office's folder:"
		for how in "chart object" "chart" "chart, hfs text"; do charts "$copied" "$inside/$stem-charts" "$how" && break; done
		;;
	emf)
		say " inside Office's folder:"
		metafile "$copied" "$inside/$stem.pdf"
		;;
	*) say "  not a .pptx, .docx, .xlsx, .xlsm or .emf: left alone" ;;
	esac
	say ""
done

cp -R "$inside" "$out/inside" 2>/dev/null
say "The report is $report; what was made inside Office's folder is copied to $out/inside."
