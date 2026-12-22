package main

// The app is built twice from the same code (3 Dec 2026):
//   edition "public" - what testers and everyone else download from the GitHub release. No developer tools.
//   edition "dev"    - Whiskee's own build: developer mode (works from the master settings file, publishes official
//                      profiles). It updates from releases like any other and stays the personal one.
// Set at build time: -X main.edition=dev

var edition = "public"

// personal is remembered on Whiskee's PC once a dev build has run there (config.json), so the app can update itself
// from a release and keep its developer tools.
var personal bool

func isDev() bool { return edition == "dev" || personal }

// termsVersion is the version of the first-run disclaimer. Raise it when its wording changes and everyone is asked
// to accept it again.
const termsVersion = "1"
