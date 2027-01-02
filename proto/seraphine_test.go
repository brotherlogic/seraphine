package proto_test

import (
	"testing"

	pb "github.com/brotherlogic/seraphine/proto"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
)

func TestPRContainer(t *testing.T) {
	container := &pb.PRContainer{
		Repo:        "brotherlogic/seraphine",
		PrNumber:    149,
		ContainerId: "test-container-id",
	}

	if container.GetRepo() != "brotherlogic/seraphine" {
		t.Errorf("expected repo brotherlogic/seraphine, got %v", container.GetRepo())
	}
	if container.GetPrNumber() != 149 {
		t.Errorf("expected pr_number 149, got %v", container.GetPrNumber())
	}
	if container.GetContainerId() != "test-container-id" {
		t.Errorf("expected container_id test-container-id, got %v", container.GetContainerId())
	}

	state := &pb.ServerState{
		PrContainers: []*pb.PRContainer{container},
	}

	if len(state.GetPrContainers()) != 1 {
		t.Fatalf("expected 1 pr container, got %v", len(state.GetPrContainers()))
	}
	if state.GetPrContainers()[0].GetContainerId() != "test-container-id" {
		t.Errorf("expected container id test-container-id, got %v", state.GetPrContainers()[0].GetContainerId())
	}
}

func TestServerStateAlertedInvitationIds(t *testing.T) {
	state := &pb.ServerState{
		EnrolledRepositories: []string{"brotherlogic/seraphine"},
		PrContainers: []*pb.PRContainer{
			{
				Repo:        "brotherlogic/seraphine",
				PrNumber:    1,
				ContainerId: "cid-1",
			},
		},
		AlertedInvitationIds: []int64{101, 202},
	}

	ids := state.GetAlertedInvitationIds()
	if len(ids) != 2 || ids[0] != 101 || ids[1] != 202 {
		t.Fatalf("expected alerted_invitation_ids [101 202], got %v", ids)
	}

	data, err := proto.Marshal(state)
	if err != nil {
		t.Fatalf("proto.Marshal failed: %v", err)
	}

	roundTripped := &pb.ServerState{}
	if err := proto.Unmarshal(data, roundTripped); err != nil {
		t.Fatalf("proto.Unmarshal failed: %v", err)
	}

	if len(roundTripped.GetEnrolledRepositories()) != 1 || roundTripped.GetEnrolledRepositories()[0] != "brotherlogic/seraphine" {
		t.Errorf("unexpected enrolled_repositories: %v", roundTripped.GetEnrolledRepositories())
	}
	if len(roundTripped.GetPrContainers()) != 1 || roundTripped.GetPrContainers()[0].GetContainerId() != "cid-1" {
		t.Errorf("unexpected pr_containers: %v", roundTripped.GetPrContainers())
	}
	gotIDs := roundTripped.GetAlertedInvitationIds()
	if len(gotIDs) != 2 || gotIDs[0] != 101 || gotIDs[1] != 202 {
		t.Errorf("expected round-tripped alerted_invitation_ids [101 202], got %v", gotIDs)
	}

	// Backward compatibility: legacy wire bytes containing only field 1 (enrolled_repositories)
	var legacy []byte
	legacy = protowire.AppendTag(legacy, 1, protowire.BytesType)
	legacy = protowire.AppendString(legacy, "brotherlogic/legacy-repo")

	decoded := &pb.ServerState{}
	if err := proto.Unmarshal(legacy, decoded); err != nil {
		t.Fatalf("proto.Unmarshal of legacy payload failed: %v", err)
	}
	if len(decoded.GetEnrolledRepositories()) != 1 || decoded.GetEnrolledRepositories()[0] != "brotherlogic/legacy-repo" {
		t.Errorf("expected legacy enrolled_repositories [brotherlogic/legacy-repo], got %v", decoded.GetEnrolledRepositories())
	}
	if len(decoded.GetAlertedInvitationIds()) != 0 {
		t.Errorf("expected empty alerted_invitation_ids for legacy payload, got %v", decoded.GetAlertedInvitationIds())
	}
}
