//go:build windows

package miner

// Op Windows reserveert XMRig geen vaste "huge pages" in het systeem; er is niets terug te geven.
func releaseHugePages() int { return 0 }
