// Package chromium is Panesthesia's one door to the browser that draws the panes. It finds an
// installed Chrome or Edge, starts it with no window and with a profile of Panesthesia's own,
// and speaks the DevTools protocol to it over a private pipe (ADR 0003).
//
// No DevTools port is ever opened: a port hands the whole browser to any program that finds it,
// and a pipe belongs to the two processes that hold it.
package chromium
