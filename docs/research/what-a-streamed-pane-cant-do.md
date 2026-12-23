# What a streamed pane can't do

- Date: 2026-12-23
- Status: informs the streaming proof ([#2](https://github.com/risadams/Panesthesia/issues/2)). It isn't the proof itself.

A pane is a picture of a page, and the pointer and keys are sent to it. Anything a browser does outside the page is missing. A throwaway program tried each thing below in Chrome with no window, on GitHub's Windows, macOS and Linux machines: Chrome 159.0.8154.59 on the first two and Chrome 158.0.8127.88 on Linux. All three gave the same answers except where noted.

**Nothing here is a reason to choose Electron.** One group needs real work: whatever the browser draws in a window of its own.

## Works as it is

| Thing | What happened |
|---|---|
| Hover, press, double click, wheel | The page reacts, and the picture shows it |
| Selecting text by dragging | Selected, and shown |
| Dragging and dropping inside a page | `dragstart` and `drop` both arrive |
| A page's own right-click menu | `contextmenu` arrives. The browser's menu doesn't appear, so the window can offer its own |

## Works once it's sent

| Thing | What happened |
|---|---|
| Typing | Letters arrive, and the caret shows once the page is told that it has focus. #22 |
| Input methods | A word being composed is shown underlined in the field, and is then replaced by the finished one. #22 |
| Copy and paste | Both work inside the browser, but its clipboard is its own. On Windows the system's clipboard was left as it was. #22 |

## The browser reports it, and the window has to answer

| Thing | What happened |
|---|---|
| `alert`, `confirm` and `prompt` | The page **stops** until it's answered. Nothing in the picture says so. #24 |
| Choosing a file | Reported once that is asked for. Otherwise nothing happens at all. #24 |
| Links that open a new window | A page opens that no pane shows. #24 |
| Downloads | Reported, with the file's name |
| Sign-in prompts (HTTP) | The page stays empty. The browser can report these, which wasn't tried. #24 |
| Asking for the location | Refused at once |

**Since then (#24)** the window asks once for every pane that asks the same, and the answer goes to them all:

- **Scripts' own questions,** and leaving a page with something unsaved. A page that waits does nothing else, not even give its picture.
- **Files** come from the system's own dialog, and every pane gets the same ones.
- **Signing in.** The browser only lets the app answer if every request is held up for it, so that is only done once a page has been refused, and until it has let someone in. One pane asks at a time, and one answer does for all.
- **New windows** are shut before anything loads in them, and their page opens in the pane instead. A script that opens an empty window to fill itself gets nothing, and the pane says so.
- **Downloads** are refused, because six panes would fetch six copies. The pane says so.

File choosers in a frame from another site aren't covered.

## Never in the picture

| Thing | What happened |
|---|---|
| Drop-downs (`<select>`) | Opens, unseen. On Windows and Linux the arrow keys and Enter still chose from it. On macOS they didn't. #23 |
| Date and colour pickers | The field takes the press, and no picker is shown. #23 |
| Suggestions (`<datalist>`) | Typing works, and the list isn't shown. #23 |
| Tooltips (`title`) | Never appear. #23 |

**Since then (#23)** the window shows its own for all four, on Windows and Linux. macOS wasn't tried. What it took:

- The page can be asked what is open (`:open`), whoever opened it. The browser's own is then closed, without the page hearing of it.
- With a mouse, a calendar closes by itself at once, because the browser has no window to put it in. It has to be noticed right away.
- A choice is found in the other panes by its value and its words, because lists differ by width now and then.
- Fields in a frame from another site still have none of these.

The window can draw its own for all four, because the page knows what is in them. They won't look exactly as the browser's do, which matters little: a page can't style most of them either.

## What this doesn't show

- **Edge**, and any browser but the two versions above.
- **Real input methods.** The composing was sent as the browser expects it, not typed with a real one.
- **Sound and video, full screen, printing, and PDF files.**
- **Screen readers.** A pane is a picture to them. That is a real loss, and has no answer yet.
