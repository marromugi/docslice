# Spike: Microsoft Office through AppleScript

## The question

Can Microsoft Office on a Mac, asked through `osascript`, do what docslice asks LibreOffice for, with no person
clicking anything after the first run?

## What would answer it

`office-spike/try.sh` run on a Mac that has Office, and its report:

1. PowerPoint saves a .pptx as a PDF, and Word a .docx.
2. Whether that works on a file outside Office's own folder, or only on a copy inside
   `~/Library/Group Containers/UBF8T346G9.Office/` (the sandbox asks for access with a dialog otherwise).
3. Which way of writing the place to save AppleScript takes.
4. Excel saves each chart of a workbook as a PNG, and how it counts worksheets, chart sheets and charts.
5. An EMF put on a slide comes out drawn in the PDF.
6. How long each takes, the app closed and already open.

## How to run it

On the Mac with Office:

    office-spike/try.sh

That tries the files in `office-spike/samples`; other files are tried by naming them. Only the `office-spike` folder
is needed; it uses nothing else of this repository.

The samples: `deck.pptx` (3 slides: a title, a table and a text box in メイリオ, a chart), `letter.docx` (2 pages: a
table, a list, a paragraph in ＭＳ 明朝), `book.xlsx` (2 charts on the first sheet, 1 on the second, and a sheet that
is a chart and nothing else), `picture.emf`. The first three were written by python-pptx, python-docx and openpyxl,
the EMF by LibreOffice from an SVG; LibreOffice opens all of them, and no Microsoft Office has. `pdfinfo` (poppler), when installed, adds page
counts to the report.

## What a run does outside its own folder

- Opens PowerPoint, Word and Excel, and leaves them open.
- The first time, macOS asks whether the terminal may control each app: a person has to allow it.
- A request that brings up a dialog is stopped after 120 seconds; the dialog stays in the app and has to be closed by
  hand before the next request to that app can work.
- Writes to `~/docslice-office-spike` and `~/Library/Group Containers/UBF8T346G9.Office/docslice-spike`. Removing both
  folders removes everything it made.
- The files opened show up in each app's list of recent files.
- Nothing is sent anywhere.

## Found so far

Nothing yet: the Mac this was written on has no Microsoft Office, so the AppleScript in `try.sh` has never been run or
even compiled. A failure that says the script could not be understood is a mistake in the script, not an answer.
