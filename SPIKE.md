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

That tries `office-spike/files/deck.pptx` and `wide.xlsx`, the questions not answered yet; other files are tried by naming them. Only the `office-spike` folder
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

First run, 2026-12-15, macOS 26.6.2, Office 16.115.3:

- Word made the PDF of `letter.docx` on a file outside Office's folder, with no dialog: 23 s with Word closed, 1 s
  or less once open. So a copy into Office's folder is not needed for Word.
- PowerPoint refused `open (POSIX file src)` written inside its tell block (error -9074), so nothing after it was
  tried. `try.sh` now opens four other ways.
- Excel answered "parameter error" (-50) somewhere in one script that opened, counted and saved; which step was not
  shown, and only the first way of saving was tried (a mistake in `try.sh`). Each step is now a script of its own, and
  saving the workbook as a PDF is tried too.
- The EMF script did not compile: `left` is not what PowerPoint calls a picture's place. The place is now left out.

Second run, the same Mac:

- Word again, 0 to 1 s.
- PowerPoint opens a deck given as a POSIX path, an alias or HFS text, and from the shell: the -9074 was `POSIX file`
  inside the tell block. Every save returned without an error and no PDF was there when the script, which closed the
  deck right after, ended. `try.sh` now waits for the file before closing.
- Excel counts: 3 sheets, 2 worksheets, and the charts on each. `save as picture` fails with -50 on a chart object
  and on its chart, with or without a type, outside and inside Office's folder. Saving the workbook, or a worksheet,
  as a PDF works on a file outside Office's folder with no dialog; all three PDFs were the same size, so what each
  holds is not known yet. `try.sh` now says the pages of each PDF and the first words of each page.
- Nothing differed between outside and inside Office's folder, so inside is now tried only when outside fails.

Third run, the same Mac:

- Excel saves the whole workbook as a PDF whichever sheet is named: 5 pages for `book.xlsx`, in sheet order. A
  worksheet's cells and its charts fall on pages as it prints (the two charts of the first sheet on a page of their
  own, after the cells); the sheet that is a chart and nothing else is one page. Saving a chart itself makes nothing.
  So a chart's picture can come from a page of a PDF, of a copy of the workbook where each chart is a chart sheet.
- Word: 2 pages, as LibreOffice lays the same file out.
- PowerPoint puts an EMF on a slide (the slide then counts 3 shapes).
- PowerPoint, saving: with no file at the place, three ways failed with "cannot make the file into an alias" (-1700),
  so it wants a file that is there; with an empty file there and an alias given, no error, and the file was still
  empty 30 s later. The run before, the same requests gave no error at all. Where, if anywhere, it writes is the open
  question: `try.sh` now tries seven ways and then looks for anything written under PowerPoint's own folder, Office's
  folder and its own.

Seen by the developer in the PDFs of the third run: a chart wider than a page is cut over several pages.

- `files/wide.xlsx` asks whether a sheet set to fit one page keeps a chart whole. It holds the same 60 cm wide chart
  on a sheet as it is (WIDE-PLAIN) and on a sheet set to fit one page (WIDE-FIT), and a 70 cm tall one set to fit
  (TALL-FIT). LibreOffice makes 4 pages of the first and 1 of each of the others; Excel is asked next. The copy of a
  workbook docslice gives to draw its charts is written by docslice, so it can set this on each chart's sheet.

Fourth run, the same Mac:

- PowerPoint saves the PDF when the place is given as `POSIX file` (or as HFS text) and an empty file is already
  there: 3 pages of `deck.pptx`, at once, on a file outside Office's folder, with no dialog. Given as a plain POSIX
  path it writes nothing there; a bare name is written into
  `~/Library/Containers/com.microsoft.Powerpoint/Data/`. Inside its own folder no empty file is needed.
- Excel keeps a chart whole on a sheet set to fit one page: of `wide.xlsx`, WIDE-PLAIN is cut over 4 pages, WIDE-FIT
  and TALL-FIT are 1 page each. That PDF took 46 s; the ones before took 9 s the first time and 1 s after.

## The answer

Yes, for all three, on a file anywhere, with nobody clicking once the terminal is allowed to control each app:

| | how | time once the app is open |
|---|---|---|
| .docx to PDF | Word: `save as doc file name <POSIX path> file format format PDF` | 1 s |
| .pptx to PDF | PowerPoint: an empty file made first, then `save deck in (POSIX file <path>) as save as PDF`, the file turned into `POSIX file` outside the tell block; the deck opened with `open <POSIX path>` | 1 s |
| a chart's picture | Excel: `save workbook as book filename <POSIX path> file format PDF file format` on a workbook where the chart is alone on a sheet set to fit one page; `save as picture` fails (-50) | 1 s, at times far more |

Not seen: an EMF's PDF (putting it on a slide works, and so does saving; the two were not run together after the
save was found), and whether any of the pictures looks right, which takes eyes. Left on that Mac besides the two
folders: `docslice-spike-deck-*.pdf` in `~/Library/Containers/com.microsoft.Powerpoint/Data` and its `Documents`.

The Mac this is written on has no Microsoft Office, so each change to the AppleScript in `try.sh` is first run on the
other Mac. A failure that says the script could not be understood is a mistake in the script, not an answer.
