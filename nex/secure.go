package nex

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"os"
	"strconv"

	nex "github.com/PretendoNetwork/nex-go/v2"
	common_ranking "github.com/PretendoNetwork/nex-protocols-common-go/v2/ranking"
	common_secure "github.com/PretendoNetwork/nex-protocols-common-go/v2/secure-connection"
	common_utility "github.com/PretendoNetwork/nex-protocols-common-go/v2/utility"
	ranking "github.com/PretendoNetwork/nex-protocols-go/v2/ranking"
	secure "github.com/PretendoNetwork/nex-protocols-go/v2/secure-connection"
	utility "github.com/PretendoNetwork/nex-protocols-go/v2/utility"
	"github.com/Protarium-Network/olliolli-nex/database"
	"github.com/Protarium-Network/olliolli-nex/globals"
)

var SecureServer *nex.PRUDPServer
var SecureEndpoint *nex.PRUDPEndPoint

// Protocols this server answers. Any other protocol ID the game calls is
// logged as UNHANDLED so it can be added after a console test.
var handledProtocols = map[uint16]string{
	0x0B: "SecureConnection",
	0x6E: "Utility",
	0x70: "Ranking",
}

// Well-known NEX protocol IDs, only used to make the logs readable.
var knownProtocols = map[uint16]string{
	0x03: "NATTraversal",
	0x0E: "Notification",
	0x15: "MatchMaking",
	0x19: "AccountManagement",
	0x32: "MatchMakingExt",
	0x64: "MatchmakeExtension",
	0x17: "Messaging",
	0x1B: "MessageDelivery",
	0x6D: "Subscriber",
	0x73: "DataStore",
	0x78: "Matchmake Referee",
}

func StartSecureServer() {
	SecureServer = nex.NewPRUDPServer()

	// See authentication.go.
	SecureServer.PRUDPV1Settings.LegacyConnectionSignature = globals.LegacyConnectionSignature

	SecureEndpoint = nex.NewPRUDPEndPoint(1)
	SecureEndpoint.IsSecureEndPoint = true
	SecureEndpoint.ServerAccount = globals.SecureServerAccount
	SecureEndpoint.AccountDetailsByPID = globals.AccountDetailsByPID
	SecureEndpoint.AccountDetailsByUsername = globals.AccountDetailsByUsername
	SecureServer.BindPRUDPEndPoint(SecureEndpoint)

	SecureServer.LibraryVersions.SetDefault(nex.NewLibraryVersion(int(globals.NEXMajor), int(globals.NEXMinor), int(globals.NEXPatch)))
	SecureServer.AccessKey = globals.AccessKey
	SecureServer.ByteStreamSettings.UseStructureHeader = globals.UseStructureHeader

	SecureEndpoint.OnData(func(packet nex.PacketInterface) {
		request := packet.RMCMessage()
		if request == nil {
			return
		}
		pid := uint64(packet.Sender().PID())
		protocolID := uint16(request.ProtocolID)
		if name, ok := handledProtocols[protocolID]; ok {
			fmt.Printf("[OLLI Secure] PID=%d %s method=0x%02X\n", pid, name, request.MethodID)
			return
		}
		name := knownProtocols[protocolID]
		if name == "" {
			name = "unknown"
		}
		// The data the game sends is dumped so the missing protocol can be
		// implemented from a real capture.
		globals.Logger.Warningf("[OLLI Secure] UNHANDLED PID=%d protocol=0x%02X (%s) method=0x%02X params (%d bytes): %x",
			pid, protocolID, name, request.MethodID, len(request.Parameters), request.Parameters)
	})

	SecureEndpoint.OnError(func(err *nex.Error) {
		globals.Logger.Errorf("[OLLI Secure] %v", err)
	})

	SecureEndpoint.OnConnectionEnded(func(connection *nex.PRUDPConnection) {
		fmt.Printf("[OLLI Secure] PID=%d disconnected\n", uint64(connection.PID()))
	})

	registerSecureServerProtocols()

	port, _ := strconv.Atoi(os.Getenv("PN_OLLI_SECURE_PORT"))
	globals.Logger.Successf("[OLLI] Secure server listening on UDP %d", port)
	SecureServer.Listen(port)
}

// registerSecureServerProtocols registers the protocols OlliOlli uses:
// Ranking (level leaderboards, and the Daily Grind boards as categories
// 101-107) and Utility (unique IDs for score uploads), verified on console.
// Anything else the game calls shows up in the logs as UNHANDLED.
func registerSecureServerProtocols() {
	secureProtocol := secure.NewProtocol()
	SecureEndpoint.RegisterServiceProtocol(secureProtocol)
	secureCommon := common_secure.NewCommonProtocol(secureProtocol)
	secureCommon.EnableInsecureRegister()
	secureCommon.CreateReportDBRecord = database.CreateReportDBRecord

	utilityProtocol := utility.NewProtocol()
	SecureEndpoint.RegisterServiceProtocol(utilityProtocol)
	utilityCommon := common_utility.NewCommonProtocol(utilityProtocol)
	utilityCommon.GenerateNEXUniqueID = generateNEXUniqueID

	rankingProtocol := ranking.NewProtocol()
	SecureEndpoint.RegisterServiceProtocol(rankingProtocol)
	rankingCommon := common_ranking.NewCommonProtocol(rankingProtocol)
	rankingCommon.GetRankingsAndCountByCategoryAndRankingOrderParam = database.OlliGetRankingsAndCountByCategoryAndRankingOrderParam
	rankingCommon.GetRankingsByMode = database.OlliGetRankings
	rankingCommon.GetCommonData = database.OlliGetCommonData
	rankingCommon.UploadCommonData = database.OlliUploadCommonData
	rankingCommon.InsertRankingByPIDAndRankingScoreData = database.OlliInsertRankingByPIDAndRankingScoreData
}

// generateNEXUniqueID returns a random non-zero 63-bit ID.
func generateNEXUniqueID() uint64 {
	var buf [8]byte
	for {
		if _, err := rand.Read(buf[:]); err != nil {
			globals.Logger.Errorf("[OLLI] unique ID generation failed: %v", err)
			continue
		}
		id := binary.LittleEndian.Uint64(buf[:]) & 0x7FFFFFFFFFFFFFFF
		if id != 0 {
			return id
		}
	}
}
