package minionsync

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/builds"
	"github.com/logoscore/logos-core/core/pkg/factorytokens"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// HelloHookCaller makes a factory.hello RPC call over the control plane.
type HelloHookCaller interface {
	Call(ctx context.Context, queue, opType string, payload any, timeout time.Duration) (protocol.ReplyEnvelope, error)
}

// HelloHookRegistry looks up online factory instances and latest registered
// build schemas for hello_hook resolution.
type HelloHookRegistry interface {
	ListActive(ctx context.Context) ([]models.Module, error)
	LatestBuildSchema(ctx context.Context, moduleName string) (*models.ModuleBuildSchema, error)
}

// WithHelloHook enables factory.hello dispatch for factories that declare
// hello_hook in their build schema (docs: contracts/hello-hook.md).
func (s *Service) WithHelloHook(rpc HelloHookCaller, reg HelloHookRegistry, tokens *factorytokens.Service) *Service {
	s.helloHookRPC = rpc
	s.helloHookReg = reg
	s.helloHookTokens = tokens
	return s
}

// WithHelloHookLinks sets the build link signer used to attach signed sidecar
// download URLs to factory.hello requests.
func (s *Service) WithHelloHookLinks(links *builds.Links) *Service {
	s.helloHookLinks = links
	return s
}

type helloHookContext struct {
	event       string
	operationID uuid.UUID
	sessionID   uuid.UUID
	buildID     uuid.UUID
	moduleName  string
	target      string
	platform    string
	staged      bool
	peer        string
	conn        protocol.FactoryHelloConn
	envelope    string
	codec       *protocol.BuildCodec
	hello       protocol.HelloItem
	buildSnap   protocol.FactoryHelloBuild
	sidecars    []models.BuildSidecar
	creator     models.ModuleActor
	pinnedInst  string
	pinnedDev   bool
}

// runHelloHook executes factory.hello when the target's effective build schema
// declares an active hello_hook for hctx.event.
//
// Returns:
//   - (data, "", nil) when no hook applies or when factory.hello succeeded;
//   - (nil, warningMsg, nil) when a non-required hook failed (fail-open);
//   - (nil, "", err) when a required hook failed (fail-closed).
func (s *Service) runHelloHook(ctx context.Context, hctx helloHookContext) ([]byte, string, error) {
	if s.helloHookRPC == nil || s.helloHookReg == nil || hctx.moduleName == "" {
		return nil, "", nil
	}
	instances, err := s.eligibleHelloHookInstances(ctx, hctx.moduleName, hctx.pinnedInst, hctx.pinnedDev)
	if err != nil {
		s.logger.Warn("hello_hook: list active factories failed", zap.String("module", hctx.moduleName), zap.Error(err))
	}

	// Find candidate instances whose schema declares an active hello_hook for
	// this target and event. If no online instance matches, check the
	// factory's latest registered schema to see if hello_hook is declared and
	// whether it is required.
	type candidate struct {
		inst models.Module
		hook *protocol.BuildHelloHook
	}
	var candidates []candidate
	var fallbackDecl *protocol.BuildHelloHook
	for _, inst := range instances {
		if inst.Build == nil {
			continue
		}
		target, ok := inst.Build.BuildSchema.Target(hctx.target)
		if !ok {
			continue
		}
		decl := inst.Build.BuildSchema.TargetHelloHook(target)
		if decl == nil {
			continue
		}
		if hctx.event == protocol.HelloHookEventRehello && !decl.Rehello {
			continue
		}
		if fallbackDecl == nil {
			fallbackDecl = decl
		}
		candidates = append(candidates, candidate{inst: inst, hook: decl})
	}

	if len(candidates) == 0 {
		// No online eligible instance had an active hello_hook for this target.
		// Check whether the factory's latest registered schema declares one
		// (e.g. all instances or the pinned dev instance are offline).
		if sc, scErr := s.helloHookReg.LatestBuildSchema(ctx, hctx.moduleName); scErr == nil && sc != nil {
			if target, ok := sc.BuildSchema.Target(hctx.target); ok {
				if decl := sc.BuildSchema.TargetHelloHook(target); decl != nil {
					if hctx.event != protocol.HelloHookEventRehello || decl.Rehello {
						msg := fmt.Sprintf("hello_hook skipped: no online %s factory instance available", hctx.moduleName)
						if hctx.pinnedDev && hctx.pinnedInst != "" {
							msg = fmt.Sprintf("hello_hook skipped: pinned factory instance %s is offline", hctx.pinnedInst)
						}
						if decl.Required {
							return nil, "", errors.New(msg)
						}
						return nil, msg, nil
					}
				}
			}
		}
		return nil, "", nil
	}

	callID := uuid.New()
	maxData := maxHelloDataBytes(hctx.conn.MaxMessage, hctx.envelope, hctx.codec)
	helloInfo := factoryHelloInfoFrom(hctx.hello)
	var actor *protocol.Actor
	if hctx.creator.ID != "" {
		actor = hctx.creator.Protocol()
	}

	var lastErr error
	var lastRequired bool
	for _, cand := range candidates {
		timeout := cand.hook.CallTimeout()
		deadline := s.now().Add(timeout)
		lastRequired = cand.hook.Required

		buildSnap := hctx.buildSnap
		if len(hctx.sidecars) > 0 && s.helloHookLinks != nil {
			buildSnap.Sidecars = builds.SignSidecars(s.helloHookLinks, hctx.buildID, hctx.sidecars, deadline.Add(time.Minute))
		}
		req := protocol.FactoryHelloRequest{
			CallID:       callID.String(),
			OperationID:  hctx.operationID.String(),
			SessionID:    hctx.sessionID.String(),
			BuildID:      hctx.buildID.String(),
			Deadline:     deadline.UTC(),
			Event:        hctx.event,
			Staged:       hctx.staged,
			Target:       hctx.target,
			Platform:     hctx.platform,
			Peer:         hctx.peer,
			Conn:         hctx.conn,
			MaxDataBytes: maxData,
			Hello:        helloInfo,
			Build:        buildSnap,
			Actor:        actor,
		}
		if len(cand.hook.APIScopes) > 0 && s.helloHookTokens != nil {
			tok, scopes := factorytokens.MintForHello(ctx, s.helloHookTokens, callID, hctx.operationID, hctx.sessionID,
				hctx.buildID, hctx.moduleName, cand.hook.APIScopes, hctx.creator, timeout+time.Minute)
			req.APIToken = tok
			req.APIScopes = scopes
		}

		rep, err := s.helloHookRPC.Call(ctx, cand.inst.RPCQueue, protocol.TypeFactoryHello, req, timeout)
		if err != nil {
			lastErr = fmt.Errorf("factory.hello on %s: %w", cand.inst.Instance, err)
			continue
		}
		if rep.Status == protocol.StatusError || rep.Error != nil {
			code := ""
			msg := "factory.hello failed"
			if rep.Error != nil {
				code = rep.Error.Code
				if rep.Error.Message != "" {
					msg = rep.Error.Message
				}
			}
			lastErr = fmt.Errorf("factory.hello on %s (%s): %s", cand.inst.Instance, code, msg)
			if code == protocol.CodeBusy {
				continue
			}
			break
		}
		var reply protocol.FactoryHelloReply
		if len(rep.Payload) > 0 {
			if err := json.Unmarshal(rep.Payload, &reply); err != nil {
				lastErr = fmt.Errorf("factory.hello reply from %s did not decode: %w", cand.inst.Instance, err)
				break
			}
		}
		if err := reply.Validate(maxData); err != nil {
			lastErr = fmt.Errorf("factory.hello reply from %s invalid: %w", cand.inst.Instance, err)
			break
		}
		return reply.Data, "", nil
	}

	if lastErr == nil {
		lastErr = errors.New("factory.hello failed")
	}
	if lastRequired {
		return nil, "", lastErr
	}
	return nil, "hello_hook failed: " + lastErr.Error(), nil
}

func (s *Service) eligibleHelloHookInstances(ctx context.Context, moduleName, pinnedInst string, pinnedDev bool) ([]models.Module, error) {
	all, err := s.helloHookReg.ListActive(ctx)
	if err != nil {
		return nil, err
	}
	var out []models.Module
	for _, m := range all {
		if m.Type != "factory" || m.Name != moduleName || m.RPCQueue == "" {
			continue
		}
		if pinnedDev && pinnedInst != "" {
			if m.Instance != pinnedInst {
				continue
			}
		} else if m.Dev {
			continue
		}
		out = append(out, m)
	}
	return out, nil
}

func maxHelloDataBytes(connMax int, envelope string, codec *protocol.BuildCodec) int {
	limit := connMax
	if limit <= 0 || limit > protocol.MaxMinionMessageSize {
		limit = protocol.MaxMinionMessageSize
	}
	// Reserve room for the outer message envelope, hello_response fields, and
	// sealed frame overhead.
	const overhead = 256
	if codec != nil && codec.Growth > 0 {
		room := (limit - codec.Overhead - overhead) * 100 / codec.Growth
		return clampHelloData(room)
	}
	room := limit - overhead
	if envelope == protocol.EnvelopeJSON {
		room = room * 3 / 4
	}
	return clampHelloData(room)
}

func clampHelloData(n int) int {
	if n <= 0 {
		return 0
	}
	if n > protocol.MaxHelloResponseData {
		return protocol.MaxHelloResponseData
	}
	return n
}

func factoryHelloInfoFrom(h protocol.HelloItem) protocol.FactoryHelloInfo {
	info := protocol.FactoryHelloInfo{
		PID:             h.PID,
		OS:              h.OS,
		Arch:            h.Arch,
		Host:            h.Host,
		User:            h.User,
		Domain:          h.Domain,
		Proc:            h.Proc,
		Integrity:       protocol.IntegrityName(h.Integrity),
		Addrs:           h.AddrStrings(),
		Version:         h.Version,
		MachineID:       h.MachineID(),
		MaxTasks:        h.MaxTasks,
		RoundtripTimeMS: h.RoundtripTime,
		X:               maps.Clone(h.X),
	}
	if h.Sleep != nil {
		info.Sleep = &protocol.FactoryHelloSleep{
			IntervalMS: h.Sleep.Interval,
			Jitter:     h.Sleep.Jitter,
		}
	}
	if h.Ops != nil {
		info.Ops = slices.Clone(*h.Ops)
	}
	return info
}

func factoryHelloBuildFromBuild(b *models.Build) protocol.FactoryHelloBuild {
	if b == nil {
		return protocol.FactoryHelloBuild{}
	}
	out := protocol.FactoryHelloBuild{
		SchemaVersion:  b.SchemaVersion,
		FactoryVersion: b.FactoryVersion,
		Commands:       slices.Clone(b.Commands),
		CommandLoader:  b.CommandLoader,
	}
	if len(b.Values) > 0 {
		out.Values = maps.Clone(b.Values)
	}
	if b.Artifact != nil && len(b.Artifact.Metadata) > 0 {
		out.ArtifactMetadata = maps.Clone(b.Artifact.Metadata)
	}
	return out
}

func factoryHelloBuildFromSession(sess *models.MinionSession) protocol.FactoryHelloBuild {
	if sess == nil {
		return protocol.FactoryHelloBuild{}
	}
	out := protocol.FactoryHelloBuild{
		SchemaVersion:  sess.SchemaVersion,
		FactoryVersion: sess.FactoryVersion,
		Commands:       slices.Clone(sess.Commands),
		CommandLoader:  sess.CommandLoader,
	}
	if len(sess.BuildValues) > 0 {
		out.Values = maps.Clone(sess.BuildValues)
	}
	if len(sess.ArtifactMetadata) > 0 {
		out.ArtifactMetadata = maps.Clone(sess.ArtifactMetadata)
	}
	return out
}
