package resolver

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/apierr"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/machineimport"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
)

const enrichMachineMaxRetries = 5

type machinePatch struct {
	hostname   string
	os         string
	interfaces []models.Interface
	routes     []models.Route
	logins     []models.Login
}

// EnrichSessionMachine merges discovered interfaces, routes, user footprints,
// hostname, or OS into the Findings Machine linked to a minion session using
// non-destructive Keep & Add rules. Concurrent enrichments on the same machine
// retry automatically on revision conflicts, and no write or event is emitted
// when the merged state matches the stored record.
func (r *machineResolver) EnrichSessionMachine(ctx context.Context, sessionID string, input model.EnrichSessionMachineInput) (*models.Machine, error) {
	sid, err := uuid.Parse(sessionID)
	if err != nil {
		return nil, fmt.Errorf("invalid session ID: %w", err)
	}
	if r.sessionRepo == nil {
		return nil, errors.New("session repository is not configured")
	}
	s, err := r.sessionRepo.FindBySessionID(ctx, sid)
	if err != nil {
		return nil, fmt.Errorf("session not found: %w", err)
	}
	if err := r.authorizeForOperation(ctx, s.OperationID, models.OperationRoleOperator); err != nil {
		return nil, err
	}

	patch, err := buildMachinePatch(input)
	if err != nil {
		return nil, err
	}

	auth := gqlctx.AuthFromContext(ctx)
	current, err := r.ensureMachineForSession(ctx, *s, auth)
	if err != nil {
		return nil, err
	}

	for range enrichMachineMaxRetries {
		updates := computeMachineEnrichUpdates(current, *s, patch)
		if len(updates) == 0 {
			return current, nil
		}
		err = r.machineRepo.Update(repository.WithExpectedRev(ctx, current.Rev), current, updates)
		if err == nil {
			updated, findErr := r.machineRepo.FindByID(ctx, current.MachineID)
			if findErr != nil {
				return nil, fmt.Errorf("failed to fetch enriched machine: %w", findErr)
			}
			r.eventBus.Publish(eventbus.NewMachineUpdatedEvent(
				eventActor(auth),
				eventbus.MachineEventPayload{
					MachineID:   updated.MachineID.String(),
					OperationID: updated.OperationID.String(),
				},
			))
			return &updated, nil
		}
		var gqlErr *apierr.Error
		if !errors.As(err, &gqlErr) || gqlErr.Code != apierr.CodeConflict {
			return nil, fmt.Errorf("failed to enrich machine: %w", err)
		}
		fresh, findErr := r.machineRepo.FindByID(ctx, current.MachineID)
		if findErr != nil {
			return nil, fmt.Errorf("failed to reload machine after conflict: %w", findErr)
		}
		current = &fresh
	}
	return nil, apierr.Conflict("machine changed concurrently during enrichment; retry the call")
}

func (r *machineResolver) ensureMachineForSession(ctx context.Context, s models.MinionSession, auth gqlctx.AuthInfo) (*models.Machine, error) {
	key := models.FsMachineKey(s)
	m, err := r.machineRepo.FindByOperationAndKey(ctx, s.OperationID, key)
	if err != nil {
		return nil, fmt.Errorf("failed to find session machine: %w", err)
	}
	if m != nil {
		return m, nil
	}
	ensured, created, err := r.machineRepo.EnsureFromSession(ctx, s)
	if err != nil {
		return nil, fmt.Errorf("failed to ensure session machine: %w", err)
	}
	if created {
		r.eventBus.Publish(eventbus.NewMachineCreatedEvent(
			eventActor(auth),
			eventbus.MachineEventPayload{
				MachineID:   ensured.MachineID.String(),
				OperationID: ensured.OperationID.String(),
			},
		))
	}
	return ensured, nil
}

func buildMachinePatch(input model.EnrichSessionMachineInput) (machinePatch, error) {
	var patch machinePatch

	if input.RawText != nil && strings.TrimSpace(*input.RawText) != "" {
		parsed := machineimport.Parse(*input.RawText)
		if parsed.Command != "" && parsed.CommandError == "" && parsed.ErrorCount == 0 {
			patch.hostname = strings.TrimSpace(parsed.Hostname)
			rawIfaces := make([]*model.NetworkInterfaceInput, 0, len(parsed.Interfaces))
			for _, ifc := range parsed.Interfaces {
				mac := ifc.MAC
				rawIfaces = append(rawIfaces, &model.NetworkInterfaceInput{
					Name:      ifc.Name,
					Mac:       &mac,
					Addresses: ifc.Addresses,
				})
			}
			ifaces, err := sanitizeEnrichInterfaces(rawIfaces)
			if err != nil {
				return machinePatch{}, err
			}
			patch.interfaces = ifaces

			rawRoutes := make([]*model.RouteInput, 0, len(parsed.Routes))
			for _, rt := range parsed.Routes {
				gw, ifc := rt.Gateway, rt.Interface
				rawRoutes = append(rawRoutes, &model.RouteInput{
					Destination: rt.Destination,
					Gateway:     &gw,
					Interface:   &ifc,
				})
			}
			routes, err := sanitizeEnrichRoutes(rawRoutes)
			if err != nil {
				return machinePatch{}, err
			}
			patch.routes = routes

			rawLogins := make([]*model.LoginInput, 0, len(parsed.Logins))
			for _, lg := range parsed.Logins {
				from, tty, seen, count := lg.From, lg.TTY, lg.LastSeen, lg.Count
				rawLogins = append(rawLogins, &model.LoginInput{
					User:     lg.User,
					From:     &from,
					Tty:      &tty,
					LastSeen: &seen,
					Count:    &count,
				})
			}
			patch.logins = sanitizeEnrichLogins(rawLogins)
		}
	}

	if input.Hostname != nil && strings.TrimSpace(*input.Hostname) != "" {
		patch.hostname = strings.TrimSpace(*input.Hostname)
	}
	if input.Os != nil && strings.TrimSpace(*input.Os) != "" {
		patch.os = strings.ToLower(strings.TrimSpace(*input.Os))
	}
	if len(input.Interfaces) > 0 {
		ifaces, err := sanitizeEnrichInterfaces(input.Interfaces)
		if err != nil {
			return machinePatch{}, err
		}
		patch.interfaces, _ = mergeInterfacesKeepAdd(patch.interfaces, ifaces)
	}
	if len(input.Routes) > 0 {
		routes, err := sanitizeEnrichRoutes(input.Routes)
		if err != nil {
			return machinePatch{}, err
		}
		patch.routes, _ = mergeRoutesKeepAdd(patch.routes, routes)
	}
	if len(input.Logins) > 0 {
		logins := sanitizeEnrichLogins(input.Logins)
		patch.logins, _ = mergeLoginsKeepAdd(patch.logins, logins)
	}
	return patch, nil
}

func sanitizeEnrichInterfaces(in []*model.NetworkInterfaceInput) ([]models.Interface, error) {
	var out []models.Interface
	for _, ifc := range in {
		if ifc == nil {
			continue
		}
		name := strings.TrimSpace(ifc.Name)
		mac := strings.TrimSpace(strDeref(ifc.Mac))
		var addrs []string
		for _, raw := range ifc.Addresses {
			trimmed := strings.TrimSpace(raw)
			if trimmed == "" {
				continue
			}
			p, err := netip.ParsePrefix(stripCIDRZone(trimmed))
			if err != nil {
				return nil, fmt.Errorf("invalid interface address %q (expected CIDR, e.g. 10.0.5.12/24)", trimmed)
			}
			addr := p.Addr().Unmap()
			if isEnrichNoiseAddr(addr) {
				continue
			}
			canon := netip.PrefixFrom(addr, p.Bits()).String()
			if !slices.Contains(addrs, canon) {
				addrs = append(addrs, canon)
			}
		}
		// Without at least one non-noise CIDR address there is no L2/L3 subnet
		// segment for topology derivation.
		if len(addrs) == 0 {
			continue
		}
		out, _ = mergeInterfacesKeepAdd(out, []models.Interface{{Name: name, MAC: mac, Addresses: addrs}})
	}
	return out, nil
}

func sanitizeEnrichRoutes(in []*model.RouteInput) ([]models.Route, error) {
	var out []models.Route
	for _, rt := range in {
		if rt == nil {
			continue
		}
		destRaw := strings.TrimSpace(rt.Destination)
		gwRaw := strings.TrimSpace(strDeref(rt.Gateway))
		iface := strings.TrimSpace(strDeref(rt.Interface))
		if destRaw == "" && gwRaw == "" && iface == "" {
			continue
		}
		if destRaw == "" {
			return nil, errors.New("route destination is required")
		}
		destPrefix, err := netip.ParsePrefix(stripCIDRZone(destRaw))
		if err != nil {
			return nil, fmt.Errorf("invalid route destination %q (expected CIDR, e.g. 0.0.0.0/0)", destRaw)
		}
		// On-link routes carry no gateway and do not represent a next-hop pivot.
		if gwRaw == "" {
			continue
		}
		gwAddr, err := netip.ParseAddr(stripAddrZone(gwRaw))
		if err != nil {
			return nil, fmt.Errorf("invalid route gateway %q (expected an IP address)", gwRaw)
		}
		gwAddr = gwAddr.Unmap()
		destAddr := destPrefix.Addr().Unmap()
		destCanon := netip.PrefixFrom(destAddr, destPrefix.Bits()).Masked()
		if gwAddr.IsUnspecified() || gwAddr.IsLoopback() || isEnrichNoiseRouteDest(destCanon) {
			continue
		}
		out, _ = mergeRoutesKeepAdd(out, []models.Route{{
			Destination: destCanon.String(),
			Gateway:     gwAddr.String(),
			Interface:   iface,
		}})
	}
	return out, nil
}

func sanitizeEnrichLogins(in []*model.LoginInput) []models.Login {
	var out []models.Login
	for _, lg := range in {
		if lg == nil {
			continue
		}
		user := strings.TrimSpace(lg.User)
		if user == "" || strings.HasSuffix(user, "$") {
			continue
		}
		count := 1
		if lg.Count != nil && *lg.Count > 0 {
			count = *lg.Count
		}
		out, _ = mergeLoginsKeepAdd(out, []models.Login{{
			User:     user,
			From:     strings.TrimSpace(strDeref(lg.From)),
			TTY:      strings.TrimSpace(strDeref(lg.Tty)),
			LastSeen: strings.TrimSpace(strDeref(lg.LastSeen)),
			Count:    count,
		}})
	}
	return out
}

func computeMachineEnrichUpdates(current *models.Machine, s models.MinionSession, patch machinePatch) map[string]any {
	updates := make(map[string]any)

	if patch.hostname != "" && patch.hostname != current.Hostname && canUpgradeMachineHostname(current.Hostname, s) {
		updates["hostname"] = patch.hostname
	}
	if patch.os != "" && strings.TrimSpace(current.OS) == "" {
		updates["os"] = patch.os
	}
	if merged, changed := mergeInterfacesKeepAdd(current.Interfaces, patch.interfaces); changed {
		updates["interfaces"] = merged
	}
	if merged, changed := mergeRoutesKeepAdd(current.Routes, patch.routes); changed {
		updates["routes"] = merged
	}
	if merged, changed := mergeLoginsKeepAdd(current.Logins, patch.logins); changed {
		updates["logins"] = merged
	}
	return updates
}

func canUpgradeMachineHostname(current string, s models.MinionSession) bool {
	cur := strings.TrimSpace(current)
	if cur == "" || cur == "unknown" {
		return true
	}
	if s.Number > 0 && cur == fmt.Sprintf("session-%d", s.Number) {
		return true
	}
	_, err := netip.ParseAddr(stripAddrZone(cur))
	return err == nil
}

func mergeInterfacesKeepAdd(existing, incoming []models.Interface) ([]models.Interface, bool) {
	if len(incoming) == 0 {
		return existing, false
	}
	out := make([]models.Interface, 0, len(existing)+len(incoming))
	for _, ifc := range existing {
		out = append(out, models.Interface{
			Name:      ifc.Name,
			MAC:       ifc.MAC,
			Addresses: slices.Clone(ifc.Addresses),
		})
	}
	changed := false
	for _, inc := range incoming {
		incName := strings.ToLower(strings.TrimSpace(inc.Name))
		incMAC := strings.ToLower(strings.TrimSpace(inc.MAC))
		idx := slices.IndexFunc(out, func(d models.Interface) bool {
			name := strings.ToLower(strings.TrimSpace(d.Name))
			mac := strings.ToLower(strings.TrimSpace(d.MAC))
			return (incName != "" && name == incName) || (incMAC != "" && mac == incMAC)
		})
		if idx < 0 {
			out = append(out, models.Interface{
				Name:      strings.TrimSpace(inc.Name),
				MAC:       strings.TrimSpace(inc.MAC),
				Addresses: slices.Clone(inc.Addresses),
			})
			changed = true
			continue
		}
		if strings.TrimSpace(out[idx].Name) == "" && strings.TrimSpace(inc.Name) != "" {
			out[idx].Name = strings.TrimSpace(inc.Name)
			changed = true
		}
		if strings.TrimSpace(out[idx].MAC) == "" && strings.TrimSpace(inc.MAC) != "" {
			out[idx].MAC = strings.TrimSpace(inc.MAC)
			changed = true
		}
		for _, addr := range inc.Addresses {
			if !slices.ContainsFunc(out[idx].Addresses, func(have string) bool {
				return strings.EqualFold(strings.TrimSpace(have), addr)
			}) {
				out[idx].Addresses = append(out[idx].Addresses, addr)
				changed = true
			}
		}
	}
	return out, changed
}

func mergeRoutesKeepAdd(existing, incoming []models.Route) ([]models.Route, bool) {
	if len(incoming) == 0 {
		return existing, false
	}
	out := slices.Clone(existing)
	changed := false
	for _, inc := range incoming {
		idx := slices.IndexFunc(out, func(r models.Route) bool {
			return strings.EqualFold(strings.TrimSpace(r.Destination), inc.Destination) &&
				strings.EqualFold(strings.TrimSpace(r.Gateway), inc.Gateway)
		})
		if idx < 0 {
			out = append(out, inc)
			changed = true
			continue
		}
		curIf := strings.TrimSpace(out[idx].Interface)
		nextIf := strings.TrimSpace(inc.Interface)
		if nextIf != "" && nextIf != curIf && (curIf == "" || (isBareAddr(curIf) && !isBareAddr(nextIf))) {
			out[idx].Interface = nextIf
			changed = true
		}
	}
	return out, changed
}

func mergeLoginsKeepAdd(existing, incoming []models.Login) ([]models.Login, bool) {
	if len(incoming) == 0 {
		return existing, false
	}
	out := slices.Clone(existing)
	changed := false
	for _, inc := range incoming {
		idx := slices.IndexFunc(out, func(l models.Login) bool {
			return strings.EqualFold(strings.TrimSpace(l.User), inc.User) &&
				strings.EqualFold(strings.TrimSpace(l.From), inc.From)
		})
		if idx < 0 {
			out = append(out, inc)
			changed = true
			continue
		}
		if inc.Count > out[idx].Count {
			out[idx].Count = inc.Count
			changed = true
		}
		curSeen := strings.TrimSpace(out[idx].LastSeen)
		nextSeen := strings.TrimSpace(inc.LastSeen)
		if shouldAdvanceLastSeen(curSeen, nextSeen) {
			out[idx].LastSeen = nextSeen
			if strings.TrimSpace(inc.TTY) != "" {
				out[idx].TTY = strings.TrimSpace(inc.TTY)
			}
			changed = true
		} else if strings.TrimSpace(out[idx].TTY) == "" && strings.TrimSpace(inc.TTY) != "" {
			out[idx].TTY = strings.TrimSpace(inc.TTY)
			changed = true
		}
	}
	return out, changed
}

func shouldAdvanceLastSeen(cur, next string) bool {
	if next == "" || next == cur {
		return false
	}
	if cur == "" {
		return true
	}
	tCur, okCur := parseLoginTimestamp(cur)
	tNext, okNext := parseLoginTimestamp(next)
	if okCur && okNext {
		return tNext.After(tCur)
	}
	return false
}

var loginTimeLayouts = []string{
	"2006-01-02 15:04 UTC",
	"2006-01-02 15:04:05 UTC",
	time.RFC3339,
	"2006-01-02T15:04:05",
	"2006-01-02 15:04:05",
	"2006-01-02 15:04",
}

func parseLoginTimestamp(s string) (time.Time, bool) {
	for _, layout := range loginTimeLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}

func stripAddrZone(s string) string {
	if i := strings.IndexByte(s, '%'); i >= 0 {
		return s[:i]
	}
	return s
}

func stripCIDRZone(s string) string {
	slash := strings.LastIndexByte(s, '/')
	if slash < 0 {
		return stripAddrZone(s)
	}
	return stripAddrZone(s[:slash]) + s[slash:]
}

func isBareAddr(s string) bool {
	_, err := netip.ParseAddr(stripAddrZone(s))
	return err == nil
}

func isEnrichNoiseAddr(a netip.Addr) bool {
	return !a.IsValid() || a.IsLoopback() || a.IsUnspecified() || a.IsMulticast() ||
		a.IsLinkLocalUnicast() || a.IsLinkLocalMulticast()
}

var ipv4Broadcast = netip.MustParsePrefix("255.255.255.255/32")

func isEnrichNoiseRouteDest(p netip.Prefix) bool {
	if !p.IsValid() {
		return true
	}
	a := p.Addr()
	if p.Bits() == 0 {
		// Default route (0.0.0.0/0 or ::/0) is a real gateway pivot.
		return false
	}
	if a.IsUnspecified() || a.IsLoopback() || a.IsMulticast() || a.IsLinkLocalUnicast() || a.IsLinkLocalMulticast() {
		return true
	}
	return p == ipv4Broadcast
}
