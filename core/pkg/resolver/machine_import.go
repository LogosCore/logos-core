package resolver

import (
	"github.com/logoscore/logos-core/core/pkg/apierr"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/machineimport"
)

const maxMachineImport = 1 << 20

// ParseMachineImport reads a command's output into a machine's interfaces,
// routes, logins and name (machineimport.Parse), as the API gives it.
func ParseMachineImport(text string) (*model.MachineImport, error) {
	if len(text) > maxMachineImport {
		return nil, apierr.New(apierr.CodeTooLarge, "the output is 1 MiB at most")
	}
	r := machineimport.Parse(text)
	out := &model.MachineImport{
		Hostname: r.Hostname, ErrorCount: r.ErrorCount, UsedCount: r.UsedCount, SkippedCount: r.SkippedCount,
		Lines: make([]*model.MachineImportLine, len(r.Lines)), Interfaces: make([]*model.MachineImportInterface, len(r.Interfaces)),
		Routes: make([]*model.MachineImportRoute, len(r.Routes)), Logins: make([]*model.MachineImportLogin, len(r.Logins)),
	}
	if r.Command != "" {
		c := string(r.Command)
		out.Command = &c
	}
	if r.CommandError != "" {
		e := r.CommandError
		out.CommandError = &e
	}
	for i, l := range r.Lines {
		line := &model.MachineImportLine{Raw: l.Raw, Segments: make([]*model.MachineImportSegment, len(l.Segments))}
		if l.Error != "" {
			e := l.Error
			line.Error = &e
		}
		for j, s := range l.Segments {
			line.Segments[j] = &model.MachineImportSegment{Text: s.Text, Role: model.MachineImportRole(s.Role)}
		}
		out.Lines[i] = line
	}
	for i, f := range r.Interfaces {
		out.Interfaces[i] = &model.MachineImportInterface{Name: f.Name, Mac: f.MAC, Addresses: f.Addresses}
	}
	for i, rt := range r.Routes {
		out.Routes[i] = &model.MachineImportRoute{Destination: rt.Destination, Gateway: rt.Gateway, Interface: rt.Interface}
	}
	for i, l := range r.Logins {
		out.Logins[i] = &model.MachineImportLogin{User: l.User, From: l.From, Tty: l.TTY, LastSeen: l.LastSeen, Count: l.Count}
	}
	return out, nil
}
