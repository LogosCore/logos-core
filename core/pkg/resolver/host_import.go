package resolver

import (
	"github.com/logoscore/logos-core/core/pkg/apierr"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/hostimport"
)

// maxHostImport is the most of a command's output parseHostImport reads.
const maxHostImport = 1 << 20

// ParseHostImport reads a command's output into a host's interfaces,
// routes, logins and name (hostimport.Parse), as the API gives it.
func ParseHostImport(text string) (*model.HostImport, error) {
	if len(text) > maxHostImport {
		return nil, apierr.New(apierr.CodeTooLarge, "the output is 1 MiB at most")
	}
	r := hostimport.Parse(text)
	out := &model.HostImport{
		Hostname: r.Hostname, ErrorCount: r.ErrorCount, UsedCount: r.UsedCount, SkippedCount: r.SkippedCount,
		Lines: make([]*model.HostImportLine, len(r.Lines)), Interfaces: make([]*model.HostImportInterface, len(r.Interfaces)),
		Routes: make([]*model.HostImportRoute, len(r.Routes)), Logins: make([]*model.HostImportLogin, len(r.Logins)),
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
		line := &model.HostImportLine{Raw: l.Raw, Segments: make([]*model.HostImportSegment, len(l.Segments))}
		if l.Error != "" {
			e := l.Error
			line.Error = &e
		}
		for j, s := range l.Segments {
			line.Segments[j] = &model.HostImportSegment{Text: s.Text, Role: model.HostImportRole(s.Role)}
		}
		out.Lines[i] = line
	}
	for i, f := range r.Interfaces {
		out.Interfaces[i] = &model.HostImportInterface{Name: f.Name, Mac: f.MAC, Addresses: f.Addresses}
	}
	for i, rt := range r.Routes {
		out.Routes[i] = &model.HostImportRoute{Destination: rt.Destination, Gateway: rt.Gateway, Interface: rt.Interface}
	}
	for i, l := range r.Logins {
		out.Logins[i] = &model.HostImportLogin{User: l.User, From: l.From, Tty: l.TTY, LastSeen: l.LastSeen, Count: l.Count}
	}
	return out, nil
}
