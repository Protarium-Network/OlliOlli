// Package nex is the OlliOlli (Wii U) NEX server
// (game server ID 101a5e00, access key 60e5df12, NEX 3.6.16). It uses the
// standard Wii U account server -> nex_token -> PRUDP path. Authentication
// and secure run as separate PRUDP servers on two UDP ports.
package nex

import (
	"fmt"
	"os"
	"strconv"

	nex "github.com/PretendoNetwork/nex-go/v2"
	"github.com/PretendoNetwork/nex-go/v2/constants"
	"github.com/PretendoNetwork/nex-go/v2/types"
	common_ticket_granting "github.com/PretendoNetwork/nex-protocols-common-go/v2/ticket-granting"
	ticket_granting "github.com/PretendoNetwork/nex-protocols-go/v2/ticket-granting"
	"github.com/Protarium-Network/olliolli-nex/globals"
)

var AuthenticationServer *nex.PRUDPServer
var AuthenticationEndpoint *nex.PRUDPEndPoint

func StartAuthenticationServer() {
	AuthenticationServer = nex.NewPRUDPServer()

	// Wrong value = 106-0502 / endless CONNECT retransmit (see globals/config.go).
	AuthenticationServer.PRUDPV1Settings.LegacyConnectionSignature = globals.LegacyConnectionSignature

	AuthenticationEndpoint = nex.NewPRUDPEndPoint(1)
	AuthenticationEndpoint.ServerAccount = globals.AuthenticationServerAccount
	AuthenticationEndpoint.AccountDetailsByPID = globals.AccountDetailsByPID
	AuthenticationEndpoint.AccountDetailsByUsername = globals.AccountDetailsByUsername
	AuthenticationServer.BindPRUDPEndPoint(AuthenticationEndpoint)

	AuthenticationServer.LibraryVersions.SetDefault(nex.NewLibraryVersion(int(globals.NEXMajor), int(globals.NEXMinor), int(globals.NEXPatch)))
	AuthenticationServer.AccessKey = globals.AccessKey
	AuthenticationServer.ByteStreamSettings.UseStructureHeader = globals.UseStructureHeader

	AuthenticationEndpoint.OnData(func(packet nex.PacketInterface) {
		request := packet.RMCMessage()
		if request == nil {
			return
		}
		pid := uint64(packet.Sender().PID())
		fmt.Printf("[OLLI Auth] PID=%d protocol=0x%02X method=0x%02X\n", pid, request.ProtocolID, request.MethodID)
		// Raw LoginEx parameters, to check the structure header setting
		// against a real console if login fails.
		if request.ProtocolID == 0x0A && request.MethodID == 0x02 {
			fmt.Printf("[OLLI Auth] RAW LoginEx params (%d bytes): %x\n", len(request.Parameters), request.Parameters)
		}
	})

	AuthenticationEndpoint.OnError(func(err *nex.Error) {
		globals.Logger.Errorf("[OLLI Auth] %v", err)
	})

	registerAuthenticationServerProtocols()

	port, _ := strconv.Atoi(os.Getenv("PN_OLLI_AUTH_PORT"))
	globals.Logger.Successf("[OLLI] Authentication server listening on UDP %d (NEX %d.%d.%d, access key %s, structure header %t, legacy signature %t)",
		port, globals.NEXMajor, globals.NEXMinor, globals.NEXPatch, globals.AccessKey, globals.UseStructureHeader, globals.LegacyConnectionSignature)
	AuthenticationServer.Listen(port)
}

func registerAuthenticationServerProtocols() {
	ticketGrantingProtocol := ticket_granting.NewProtocol()
	AuthenticationEndpoint.RegisterServiceProtocol(ticketGrantingProtocol)
	commonTicketGrantingProtocol := common_ticket_granting.NewCommonProtocol(ticketGrantingProtocol)

	securePort, _ := strconv.Atoi(os.Getenv("PN_OLLI_SECURE_PORT"))

	// Keep it short (a bare IPv4): some retail binaries copy this field into
	// a small fixed-size buffer.
	secureHost := os.Getenv("PN_OLLI_SECURE_HOST")
	if secureHost == "" {
		secureHost = "localhost"
	}

	secureStationURL := types.NewStationURL("")
	secureStationURL.SetURLType(constants.StationURLPRUDPS)
	secureStationURL.SetAddress(secureHost)
	secureStationURL.SetPortNumber(uint16(securePort))
	secureStationURL.SetConnectionID(1)
	secureStationURL.SetPrincipalID(types.NewPID(2))
	secureStationURL.SetStreamID(1)
	secureStationURL.SetStreamType(constants.StreamTypeRVSecure)
	secureStationURL.SetType(uint8(constants.StationURLFlagPublic))

	commonTicketGrantingProtocol.ValidateLoginData = globals.ValidateLoginData
	commonTicketGrantingProtocol.SecureStationURL = secureStationURL
	commonTicketGrantingProtocol.BuildName = types.NewString(globals.BuildName)
	commonTicketGrantingProtocol.SecureServerAccount = globals.SecureServerAccount

	// The game reads its date (and so the Daily Grind level) from this time.
	commonTicketGrantingProtocol.ServerTime = func() types.DateTime {
		dt := types.NewDateTime(0)
		return dt.FromTimestamp(globals.GameNow())
	}
	globals.Logger.Info(globals.DailySummary())
}
