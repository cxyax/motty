// OpenTerm 对此文件作了修改。

package buildinfo

// Version is the release version of this build, the one the updater compares
// against and the one a program learns from TERM_PROGRAM_VERSION.
const Version = "0.4.62"

// TerminalProgram is the name this terminal reports to the programs it runs in
// TERM_PROGRAM. It stays the released name in a development build: a program
// asking which terminal runs it should get the same answer for every OpenTerm
// build, and a "Dev" suffix would name a terminal nothing supports.
const TerminalProgram = "OpenTerm"

// ProductName is the user-visible name of this build.
const ProductName = productName

// DataName separates development data from the installed application's data.
const DataName = dataName

// Development reports whether this binary was built with the dev tag.
const Development = development
