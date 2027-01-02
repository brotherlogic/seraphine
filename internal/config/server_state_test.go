package config

import (
	"context"
	"testing"

	pstore_client "github.com/brotherlogic/pstore/client"
	pstore_pb "github.com/brotherlogic/pstore/proto"
	pb "github.com/brotherlogic/seraphine/proto"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
)

func TestServerStateCompileAndSerialization(t *testing.T) {
	state := &pb.ServerState{
		EnrolledRepositories: []string{"repo1", "repo2"},
	}
	if len(state.GetEnrolledRepositories()) != 2 {
		t.Errorf("Expected 2 repositories, got %d", len(state.GetEnrolledRepositories()))
	}

	// Serialize the state
	data, err := proto.Marshal(state)
	if err != nil {
		t.Fatalf("proto.Marshal failed: %v", err)
	}

	// Deserialize the state
	newState := &pb.ServerState{}
	err = proto.Unmarshal(data, newState)
	if err != nil {
		t.Fatalf("proto.Unmarshal failed: %v", err)
	}

	// Verify content
	repos := newState.GetEnrolledRepositories()
	if len(repos) != 2 || repos[0] != "repo1" || repos[1] != "repo2" {
		t.Errorf("Deserialized state mismatch: expected [repo1, repo2], got %v", repos)
	}
}

func TestReadWriteServerState(t *testing.T) {
	ctx := context.Background()
	client := pstore_client.GetTestClient()

	// Initial read should return empty/default state
	state, err := ReadServerState(ctx, client)
	if err != nil {
		t.Fatalf("Failed to read initial server state: %v", err)
	}
	if len(state.GetEnrolledRepositories()) != 0 {
		t.Errorf("Expected empty repositories, got %v", state.GetEnrolledRepositories())
	}

	// Write new state
	newState := &pb.ServerState{
		EnrolledRepositories: []string{"repo1", "repo2"},
	}
	err = WriteServerState(ctx, client, newState)
	if err != nil {
		t.Fatalf("Failed to write server state: %v", err)
	}

	// Read it back
	state2, err := ReadServerState(ctx, client)
	if err != nil {
		t.Fatalf("Failed to read back server state: %v", err)
	}
	if len(state2.GetEnrolledRepositories()) != 2 {
		t.Fatalf("Expected 2 repositories, got %d", len(state2.GetEnrolledRepositories()))
	}
	if state2.GetEnrolledRepositories()[0] != "repo1" || state2.GetEnrolledRepositories()[1] != "repo2" {
		t.Errorf("Mismatch in repositories: %v", state2.GetEnrolledRepositories())
	}
}

func TestPRContainerHelpers(t *testing.T) {
	state := &pb.ServerState{}

	// Initially finding container should return nil
	if c := FindPRContainer(state, "owner/repo", 10); c != nil {
		t.Errorf("Expected nil, got %v", c)
	}

	// Add a PR container
	AddPRContainer(state, &pb.PRContainer{
		Repo:        "owner/repo",
		PrNumber:    10,
		ContainerId: "container-123",
	})

	if len(state.GetPrContainers()) != 1 {
		t.Fatalf("Expected 1 PR container, got %d", len(state.GetPrContainers()))
	}

	// Find the added container
	c := FindPRContainer(state, "owner/repo", 10)
	if c == nil {
		t.Fatalf("Expected container, got nil")
	}
	if c.GetContainerId() != "container-123" {
		t.Errorf("Expected container_id 'container-123', got '%s'", c.GetContainerId())
	}

	// Finding non-existent repo or PR number should return nil
	if FindPRContainer(state, "owner/other", 10) != nil {
		t.Errorf("Expected nil for different repo")
	}
	if FindPRContainer(state, "owner/repo", 99) != nil {
		t.Errorf("Expected nil for different PR number")
	}

	// Updating existing container should overwrite instead of duplicate
	AddPRContainer(state, &pb.PRContainer{
		Repo:        "owner/repo",
		PrNumber:    10,
		ContainerId: "container-456",
	})

	if len(state.GetPrContainers()) != 1 {
		t.Fatalf("Expected 1 PR container after update, got %d", len(state.GetPrContainers()))
	}
	if c := FindPRContainer(state, "owner/repo", 10); c == nil || c.GetContainerId() != "container-456" {
		t.Errorf("Expected updated container_id 'container-456', got %v", c)
	}

	// Remove container
	RemovePRContainer(state, "owner/repo", 10)
	if len(state.GetPrContainers()) != 0 {
		t.Errorf("Expected 0 PR containers after removal, got %d", len(state.GetPrContainers()))
	}
	if FindPRContainer(state, "owner/repo", 10) != nil {
		t.Errorf("Expected nil after removal")
	}

	// Removing non-existent container should be a no-op
	RemovePRContainer(state, "owner/repo", 10)
	if len(state.GetPrContainers()) != 0 {
		t.Errorf("Expected 0 PR containers after removing non-existent record, got %d", len(state.GetPrContainers()))
	}
}

func TestServerStateAlertedInvitationIdsPersistence(t *testing.T) {
	// proto.Marshal / proto.Unmarshal round-trip
	original := &pb.ServerState{
		EnrolledRepositories: []string{"brotherlogic/seraphine"},
		AlertedInvitationIds: []int64{1001, 2002},
	}
	data, err := proto.Marshal(original)
	if err != nil {
		t.Fatalf("proto.Marshal failed: %v", err)
	}
	unmarshaled := &pb.ServerState{}
	if err := proto.Unmarshal(data, unmarshaled); err != nil {
		t.Fatalf("proto.Unmarshal failed: %v", err)
	}
	gotIDs := unmarshaled.GetAlertedInvitationIds()
	if len(gotIDs) != 2 || gotIDs[0] != 1001 || gotIDs[1] != 2002 {
		t.Fatalf("expected unmarshaled alerted_invitation_ids [1001 2002], got %v", gotIDs)
	}

	// WriteServerState / ReadServerState round-trip
	ctx := context.Background()
	client := pstore_client.GetTestClient()

	if err := WriteServerState(ctx, client, original); err != nil {
		t.Fatalf("WriteServerState failed: %v", err)
	}
	readBack, err := ReadServerState(ctx, client)
	if err != nil {
		t.Fatalf("ReadServerState failed: %v", err)
	}
	if len(readBack.GetEnrolledRepositories()) != 1 || readBack.GetEnrolledRepositories()[0] != "brotherlogic/seraphine" {
		t.Errorf("expected enrolled_repositories [brotherlogic/seraphine], got %v", readBack.GetEnrolledRepositories())
	}
	gotIDs = readBack.GetAlertedInvitationIds()
	if len(gotIDs) != 2 || gotIDs[0] != 1001 || gotIDs[1] != 2002 {
		t.Errorf("expected read-back alerted_invitation_ids [1001 2002], got %v", gotIDs)
	}

	// Backward compatibility: legacy wire bytes with only field 1 (no field 3)
	var legacyBytes []byte
	legacyBytes = protowire.AppendTag(legacyBytes, 1, protowire.BytesType)
	legacyBytes = protowire.AppendString(legacyBytes, "brotherlogic/legacy-repo")

	_, err = client.Write(ctx, &pstore_pb.WriteRequest{
		Key: ServerStateKey,
		Value: &anypb.Any{
			TypeUrl: "type.googleapis.com/seraphine.ServerState",
			Value:   legacyBytes,
		},
	})
	if err != nil {
		t.Fatalf("writing legacy state failed: %v", err)
	}
	legacyRead, err := ReadServerState(ctx, client)
	if err != nil {
		t.Fatalf("ReadServerState on legacy payload failed: %v", err)
	}
	if len(legacyRead.GetEnrolledRepositories()) != 1 || legacyRead.GetEnrolledRepositories()[0] != "brotherlogic/legacy-repo" {
		t.Errorf("expected legacy enrolled_repositories [brotherlogic/legacy-repo], got %v", legacyRead.GetEnrolledRepositories())
	}
	if len(legacyRead.GetAlertedInvitationIds()) != 0 {
		t.Errorf("expected empty alerted_invitation_ids for legacy payload, got %v", legacyRead.GetAlertedInvitationIds())
	}
}

func TestAlertedInvitationHelpers(t *testing.T) {
	// Nil safety
	if HasAlertedInvitation(nil, 42) {
		t.Errorf("expected HasAlertedInvitation(nil, 42) to return false")
	}
	AddAlertedInvitation(nil, 42) // must not panic

	state := &pb.ServerState{}

	// Empty state lookup
	if HasAlertedInvitation(state, 42) {
		t.Errorf("expected HasAlertedInvitation on empty state to return false")
	}

	// Add first ID
	AddAlertedInvitation(state, 42)
	if !HasAlertedInvitation(state, 42) {
		t.Errorf("expected HasAlertedInvitation(state, 42) to return true")
	}
	if HasAlertedInvitation(state, 99) {
		t.Errorf("expected HasAlertedInvitation(state, 99) to return false")
	}
	if len(state.GetAlertedInvitationIds()) != 1 {
		t.Fatalf("expected 1 alerted invitation ID, got %d", len(state.GetAlertedInvitationIds()))
	}

	// Idempotency / duplicate prevention
	AddAlertedInvitation(state, 42)
	if len(state.GetAlertedInvitationIds()) != 1 {
		t.Fatalf("expected 1 alerted invitation ID after duplicate add, got %d", len(state.GetAlertedInvitationIds()))
	}

	// Multiple distinct IDs
	AddAlertedInvitation(state, 99)
	got := state.GetAlertedInvitationIds()
	if len(got) != 2 || got[0] != 42 || got[1] != 99 {
		t.Fatalf("expected alerted invitation IDs [42 99], got %v", got)
	}
	if !HasAlertedInvitation(state, 42) || !HasAlertedInvitation(state, 99) {
		t.Errorf("expected both 42 and 99 to be found by HasAlertedInvitation")
	}
}

