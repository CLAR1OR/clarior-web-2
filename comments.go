package main

import "strings"

// stripComments removes Obsidian comments (%%...%%, also over several lines)
// before rendering. Fenced code blocks and inline code spans are left alone.
// An unclosed %% hides the rest of the note, as in Obsidian.
func stripComments(body []byte) []byte {
	var out strings.Builder
	fence, inComment := "", false
	for _, line := range strings.SplitAfter(string(body), "\n") {
		if !inComment {
			var isFence bool
			if fence, isFence = trackFence(fence, line); isFence || fence != "" {
				out.WriteString(line)
				continue
			}
		}
		inComment = stripLine(&out, line, inComment)
	}
	return []byte(out.String())
}

// stripLine copies line to out without the comment parts and returns
// whether a comment is still open at the end of the line. Newlines inside a
// comment are kept so the block structure around it stays intact.
func stripLine(out *strings.Builder, line string, inComment bool) bool {
	for {
		i := strings.Index(line, "%%")
		if !inComment {
			// Inline code before the next %% is copied verbatim.
			if b := strings.IndexByte(line, '`'); b >= 0 && (i < 0 || b < i) {
				n := len(line[b:]) - len(strings.TrimLeft(line[b:], "`"))
				run := line[b : b+n]
				end := b + n
				if j := strings.Index(line[end:], run); j >= 0 {
					end += j + n
				}
				out.WriteString(line[:end])
				line = line[end:]
				continue
			}
		}
		if i < 0 {
			if !inComment {
				out.WriteString(line)
			} else if strings.HasSuffix(line, "\n") {
				out.WriteString("\n")
			}
			return inComment
		}
		if !inComment {
			out.WriteString(line[:i])
		}
		inComment = !inComment
		line = line[i+2:]
	}
}
