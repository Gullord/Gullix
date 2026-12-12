package JettyNat

import (
	"bytes"
	"context"
	"encoding/hex"
	"testing"

	"core/jetty_grpc"

	"google.golang.org/grpc"
)

func TestAuthChallengeDigestBindsExporterAndBothPeerKeys(t *testing.T) {
	challenge := bytes.Repeat([]byte{0x01}, authChallengeSize)
	exporter := bytes.Repeat([]byte{0x02}, authExporterSize)
	otherExporter := bytes.Repeat([]byte{0x03}, authExporterSize)
	initiatorKey := hex.EncodeToString(bytes.Repeat([]byte{0x04}, authPublicKeySize))
	otherInitiatorKey := hex.EncodeToString(bytes.Repeat([]byte{0x05}, authPublicKeySize))
	responderKey := hex.EncodeToString(bytes.Repeat([]byte{0x06}, authPublicKeySize))
	otherResponderKey := hex.EncodeToString(bytes.Repeat([]byte{0x07}, authPublicKeySize))

	payload, err := authChallengePayload(challenge, exporter, initiatorKey)
	if err != nil {
		t.Fatal(err)
	}
	digest, err := authChallengeDigest(payload, responderKey)
	if err != nil {
		t.Fatal(err)
	}

	otherPayload, err := authChallengePayload(challenge, otherExporter, initiatorKey)
	if err != nil {
		t.Fatal(err)
	}
	otherExporterDigest, err := authChallengeDigest(otherPayload, responderKey)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(digest, otherExporterDigest) {
		t.Fatal("digest must change when the TLS exporter changes")
	}

	otherPayload, err = authChallengePayload(challenge, exporter, otherInitiatorKey)
	if err != nil {
		t.Fatal(err)
	}
	otherInitiatorDigest, err := authChallengeDigest(otherPayload, responderKey)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(digest, otherInitiatorDigest) {
		t.Fatal("digest must change when the initiator key changes")
	}

	otherResponderDigest, err := authChallengeDigest(payload, otherResponderKey)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(digest, otherResponderDigest) {
		t.Fatal("digest must change when the responder key changes")
	}
}

func TestRequirePeerApprovalAllowsOnlyHandshakeRPCsBeforeAuthorization(t *testing.T) {
	info := &Info{authenticated: make(chan struct{}), authorized: make(chan struct{}), ctx: context.Background()}
	methods := []string{
		jetty_grpc.ControlService_GetPeerInfo_FullMethodName,
		jetty_grpc.ControlService_AuthChallenge_FullMethodName,
		jetty_grpc.ControlService_AwaitPeerApproval_FullMethodName,
	}
	for _, method := range methods {
		_, err := info.requirePeerApproval(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: method}, func(context.Context, any) (any, error) {
			return nil, nil
		})
		if err != nil {
			t.Errorf("handshake RPC %s was rejected before authorization: %v", method, err)
		}
	}

	_, err := info.requirePeerApproval(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: jetty_grpc.ControlService_SendCommand_FullMethodName}, func(context.Context, any) (any, error) {
		return nil, nil
	})
	if err == nil {
		t.Fatal("SendCommand must be rejected before authorization")
	}

	close(info.authenticated)
	_, err = info.requirePeerApproval(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: jetty_grpc.ControlService_SendCommand_FullMethodName}, func(context.Context, any) (any, error) {
		return nil, nil
	})
	if err == nil {
		t.Fatal("SendCommand must remain blocked while remote approval is pending")
	}

	close(info.authorized)
	_, err = info.requirePeerApproval(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: jetty_grpc.ControlService_SendCommand_FullMethodName}, func(context.Context, any) (any, error) {
		return nil, nil
	})
	if err != nil {
		t.Fatalf("SendCommand should be allowed after authorization: %v", err)
	}
}
