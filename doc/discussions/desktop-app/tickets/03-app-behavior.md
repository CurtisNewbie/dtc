# Define app shell behavior and backend-down UX

Type: grilling
Blocked by: 02
Status: closed
Owner: orchestrator

## Question

Decide the desktop app's user-facing behavior: window title and initial size, what happens when
`http://127.0.0.1:7788` is unreachable on launch or drops while open (WebKit error page, retry,
custom local error page), and any menu/keyboard behavior.

## Resolution

Window title `dtc`, initial size 1200x800, resizable. When the backend is unreachable, show
WebKit's built-in load error page; no custom retry/waiting UI. No custom menu or shortcuts; standard
macOS behavior only (`Cmd+Q` quits, `Cmd+W` closes the window and quits).

