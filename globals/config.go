package globals

import (
	"fmt"
	"os"
	"strings"
)

// NEX configuration for "OlliOlli" (Wii U eShop, Roll7 / Curve Digital, 2015).
//
// Sources:
//   - kinnay's nexwiiu.json (https://kinnay.github.io/data/nexwiiu.json):
//     game server ID 270163456 (0x101A5E00), title 00050000101A5E00,
//     access key 60e5df12, build "build:3_6_16_2000_0",
//     branch "branch:origin/release/ngs/3.6.x.2000".
//   - WiiUBrew title database: EUR 00050000-101A5E00 (WUP-P-ALLP),
//     USA 00050000-101A6900 (WUP-P-ALLE).
//
// GUESS: the USA copy uses its own game server ID 101a6900. kinnay only lists
// the EUR one. The account server is configured for both IDs, so either way
// works. The PRUDP server itself only cares about the access key.
const (
	AccessKey = "60e5df12"

	GameServerIDEUR = "101a5e00" // title 00050000 101A5E00 (WUP-P-ALLP), confirmed by kinnay
	GameServerIDUSA = "101a6900" // title 00050000 101A6900 (WUP-P-ALLE), GUESS

	BuildName = "build:3_6_16_2000_0"
)

// GameServerIDs lists every region this server is meant to serve.
var GameServerIDs = []string{GameServerIDEUR, GameServerIDUSA}

// Wire settings. NEX 3.6.16 comes from kinnay's build string.
// Verified on Wii U and Cemu (EUR v16): structure header ON and
// legacy connection signature OFF, the same settings as the
// NEX 3.6 Smash 4 server on this network. Env overrides:
//
//	PN_OLLI_NEX_VERSION=3.6.16
//	PN_OLLI_LEGACY_SIGNATURE=0|1   (error 106-0502 / CONNECT retries: flip this first)
//	PN_OLLI_STRUCTURE_HEADER=0|1   (LoginEx decode errors: flip this)
var (
	NEXMajor, NEXMinor, NEXPatch uint32 = 3, 6, 16

	LegacyConnectionSignature = false
	UseStructureHeader        = true
)

func init() {
	if v := strings.TrimSpace(os.Getenv("PN_OLLI_NEX_VERSION")); v != "" {
		var a, b, c uint32
		if n, _ := fmt.Sscanf(v, "%d.%d.%d", &a, &b, &c); n == 3 {
			NEXMajor, NEXMinor, NEXPatch = a, b, c
		}
	}
	if v := os.Getenv("PN_OLLI_LEGACY_SIGNATURE"); v != "" {
		LegacyConnectionSignature = v == "1"
	}
	if v := os.Getenv("PN_OLLI_STRUCTURE_HEADER"); v != "" {
		UseStructureHeader = v == "1"
	}
}
