package main

import (
	"os"
	"os/signal"
	"syscall"

	webview "github.com/webview/webview_go"
)

const (
	windowTitle    = "ticketbox"
	enableDevTools = false
)

func main() {
	w := webview.New(enableDevTools)
	defer w.Destroy()
	w.SetTitle(windowTitle)
	w.SetSize(1200, 800, webview.HintNone)

	opts, err := defaultSupervisorOptions()
	if err != nil {
		w.SetHtml(errorPageHTML("dtc failed to start: " + err.Error() + "."))
		w.Run()
		return
	}

	sup := newSupervisor(opts)
	defer sup.stop()
	setQuitHook(sup.stop)
	registerTerminationHook()
	handleSignals(sup)

	result := sup.launch()
	if result.ready {
		w.Navigate(sup.backendURL())
	} else {
		w.SetHtml(result.errorPage)
	}
	w.Run()
}

func handleSignals(sup *supervisor) {
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-sigs
		sup.stop()
		os.Exit(0)
	}()
}
