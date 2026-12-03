package main

// The app is built twice from the same code (3 Dec 2026):
//   edition "public" - what testers and everyone else download from the GitHub release. No developer tools.
//   edition "dev"    - Whiskee's own build: developer mode (works from the master settings file, publishes official
//                      profiles), never replaced by the public download.
// Set at build time: -X main.edition=dev

var edition = "public"

func isDev() bool { return edition == "dev" }

// termsVersion is the version of the first-run disclaimer. Raise it when its wording changes and everyone is asked
// to accept it again.
const termsVersion = "1"
