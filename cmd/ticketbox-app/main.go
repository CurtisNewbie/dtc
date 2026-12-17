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
	opts, err := defaultSupervisorOptions()
	if err != nil {
		runWindow(launchResult{errorPage: errorPageHTML("ticketbox failed to start: " + err.Error() + ".")}, "")
		return
	}

	sup := newSupervisor(opts)
	defer sup.stop()
	setQuitHook(sup.stop)
	handleSignals(sup)

	runWindow(sup.launch(), sup.backendURL())
}

func runWindow(result launchResult, url string) {
	w := webview.New(enableDevTools)
	defer w.Destroy()
	registerTerminationHook()
	installEditMenu()
	w.SetTitle(windowTitle)
	w.SetSize(1200, 800, webview.HintNone)
	if result.ready {
		w.Navigate(url)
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
