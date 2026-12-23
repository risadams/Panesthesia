// Package panes opens one address in several pages of different sizes, hands their pictures to
// the window, and takes the window's pointer to them.
//
// The browser is asked for each pane at the size it is shown, never larger. Making pictures is
// what limits how smoothly panes move, and pixels nobody sees cost as much as the others
// (docs/research/streaming-transport.md).
package panes
