# Prints the section of one version in CHANGELOG.md and fails if it is missing or empty.
# Usage: awk -v version=0.1.0 -f .github/release-notes.awk CHANGELOG.md

/^## / {
	inside = index($0, "## [" version "]") == 1
	next
}

inside && (NF || found) {
	print
	found = 1
}

END {
	if (!found) {
		print "CHANGELOG.md has no notes for " version > "/dev/stderr"
		exit 1
	}
}
