package ui

// mainContentCentered reports whether the main-menu content block (cover,
// lyrics and playbar) is horizontally centered in the window.
//
// Custom pages already center their reading column (see commentContentLayout),
// so the main menu uses the same centered strategy: the cover stays grouped
// with the lyrics and the playbar centers under the full-width progress bar.
// [theme].centerEverything still centers the menu list and title on top of
// this; it no longer decides whether the content block itself is centered.
func mainContentCentered() bool {
	return true
}
