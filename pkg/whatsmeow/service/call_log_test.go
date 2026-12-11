package whatsmeow_service

import (
	"testing"

	"go.mau.fi/whatsmeow/proto/waSyncAction"
	"google.golang.org/protobuf/proto"
)

// Help Flor: the call log record goes to the webhook with the fields the API reads.
func TestCallLogData(t *testing.T) {
	result := waSyncAction.CallLogRecord_CONNECTED
	record := &waSyncAction.CallLogRecord{
		CallID:       proto.String("ABC123"),
		CallResult:   &result,
		Duration:     proto.Int64(50),
		StartTime:    proto.Int64(1797030000),
		IsIncoming:   proto.Bool(false),
		IsVideo:      proto.Bool(true),
		Participants: []*waSyncAction.CallLogRecord_ParticipantInfo{{UserJID: proto.String("5565999991234@s.whatsapp.net")}},
	}
	data := (&MyClient{}).callLogData(record)
	if data["CallID"] != "ABC123" || data["CallResult"] != "CONNECTED" || data["Duration"] != int64(50) || data["IsIncoming"] != false || data["IsVideo"] != true || data["GroupJID"] != "" {
		t.Fatalf("unexpected data: %+v", data)
	}
	participants := data["Participants"].([]map[string]interface{})
	if len(participants) != 1 || participants[0]["UserJID"] != "5565999991234@s.whatsapp.net" || participants[0]["PhoneJID"] != nil {
		t.Fatalf("unexpected participants: %+v", participants)
	}
}
