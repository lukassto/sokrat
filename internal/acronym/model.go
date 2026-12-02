// Package acronym parses, orders and writes the acronym list of a LaTeX file.
package acronym

// Entry is one acronym definition with the comment lines that precede it.
type Entry struct {
	// Key is the label used by \ac{key}.
	Key string
	// Short is the abbreviation. It equals Key when the file gives none.
	Short string
	// HasShort tells whether the optional short form was written.
	HasShort bool
	// Long is the full form, verbatim.
	Long string
	// Command is the definition command that was used, without backslash.
	Command string
	// Leading holds comment lines directly above the entry, kept with it.
	Leading []string
	// Trailing is a comment after the entry on the same line, including the %.
	Trailing string
	// Line is the 1-based line of the definition in the source file.
	Line int
}

// Document is a file split into the text before the list, the list and the text after.
type Document struct {
	// Before is everything up to and including the \begin line's prefix.
	Before string
	// Options is the text after \begin{env}, for example "[ECoJ]\itemsep0pt".
	Options string
	// Entries are the definitions in file order.
	Entries []Entry
	// After starts at \end{env}.
	After string
	// Newline is the line ending the file uses.
	Newline string
	// BodyLine is the line of the first entry or of \end, for messages.
	BodyLine int
}
