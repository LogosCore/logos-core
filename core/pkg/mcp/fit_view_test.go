package mcp

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
)

// A host an import filled with thousands of logins was returned whole: one
// get_host could be hundreds of kilobytes, past the budget every page keeps.
// It is cut to the budget, logins first, and the agent told.
func TestGetMachineFitsTheBudget(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	machine := &models.Machine{MachineID: uuid.New(), OperationID: w.opA, Hostname: "jump01",
		Interfaces: []models.Interface{{Name: "eth0", Addresses: []string{"10.0.0.5/24"}}}}
	for i := 0; i < 5000; i++ {
		machine.Logins = append(machine.Logins, models.Login{User: "svc_backup_" + uuid.NewString(), From: "10.0.0.9", TTY: "pts/0", Count: i})
	}
	w.machines.byID[machine.MachineID] = machine

	res, err := handleGetMachine(ctx, s, getMachineArgs{MachineID: machine.MachineID.String()})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	if len(got) > MaxResponseBytes {
		t.Fatalf("get_machine returned %d bytes, past the %d budget", len(got), MaxResponseBytes)
	}
	if !strings.Contains(got, "of 5000 shown, to fit the response budget") || !strings.Contains(got, `"name":"eth0"`) {
		t.Fatalf("the cut was not said, or the interfaces were cut before the logins: %.300s…", got)
	}

	small := &models.Machine{MachineID: uuid.New(), OperationID: w.opA, Hostname: "dc01", Logins: []models.Login{{User: "root"}}}
	w.machines.byID[small.MachineID] = small
	res, err = handleGetMachine(ctx, s, getMachineArgs{MachineID: small.MachineID.String()})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); strings.Contains(got, "notes") {
		t.Fatalf("a machine within the budget was cut: %s", got)
	}
}

// A credential's comments have no bound of their own; its secret is never cut.
func TestGetCredentialFitsTheBudget(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	cred := &models.Credential{CredentialID: uuid.New(), OperationID: w.opA, Name: "dc01 admin",
		Type: models.CredentialTypePlaintext, Password: "S3cret!"}
	for i := 0; i < 2000; i++ {
		cred.Comments = append(cred.Comments, models.CredentialComment{Text: strings.Repeat("tried it on the file server, locked out ", 3)})
	}
	w.creds.byID[cred.CredentialID] = cred

	res, err := handleGetCredential(ctx, s, getCredentialArgs{CredentialID: cred.CredentialID.String()})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	if len(got) > MaxResponseBytes {
		t.Fatalf("get_credential returned %d bytes, past the %d budget", len(got), MaxResponseBytes)
	}
	if !strings.Contains(got, `"password":"S3cret!"`) || !strings.Contains(got, "comments: ") {
		t.Fatalf("the secret was lost or the cut not said: %.300s…", got)
	}
}
