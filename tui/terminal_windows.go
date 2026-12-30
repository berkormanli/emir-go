//go:build windows

package tui

import "context"

func watchResize(ctx context.Context, ch chan<- struct{})   {}
func watchContinue(ctx context.Context, ch chan<- struct{}) {}
func suspendProcess()                                       {}
