// Package connectdirect parses the summary output of the IBM Sterling
// Connect:Direct "select statistics" (sel stat) command.
//
// The library does not submit or transfer files. Capture sel stat output from
// the direct CLI and pass that text to parser.ParseCCode or parser.ParseCCodeIn.
package connectdirect
