// Package photostore stores downloaded pictures on disk, one file per numeric
// ID, so the API serves them itself instead of hot-linking the source. It is the
// shared part of internal/stadiumphoto and internal/playerphoto, which differ
// only in the directory, the file extension and the User-Agent.
package photostore
