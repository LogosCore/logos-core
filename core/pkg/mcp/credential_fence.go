package mcp

import "github.com/logoscore/logos-core/core/pkg/wikimd"

// Guarding the credential chip.
//
// A credential renders on a page as a fenced block whose info-string is
// exactly `logos-credential` and whose body is JSON carrying the credential's
// id. The sidecar's parser lifts such a fence into a chip; a fence it cannot
// parse is left alone, which means it renders as an ordinary code block
// showing a uuid.
//
// That failure is silent and it looked like success: the write was accepted,
// the markdown read back the way it was sent, and nothing anywhere said the
// chip had not been made. An agent hit it repeatedly, tried a bare uuid, then
// a logos://credential/ link that does not exist, and finally copied a broken
// fence off another page — which is how the broken form spreads.
//
// So a malformed fence is refused before the write lands, with the shape that
// works. Same reasoning as an unknown icon name: a refusal an agent can read
// and correct beats a write that quietly did less than it claimed.

// credentialFenceInfo is the info-string the sidecar keys on. It must stay in
// step with CREDENTIAL_FENCE_INFO in hocuspocus/src/markdown-serializer.ts.
// checkCredentialFences refuses a credential block the parser would not
// read (wikimd finds it), in words for an agent.
func checkCredentialFences(markdown string) error {
	p := wikimd.CheckCredentialFences(markdown)
	if p == nil {
		return nil
	}
	if p.Kind == wikimd.CredentialNotJSON {
		return refuse(
			"a %s block's body has to be JSON, and this one is not, so it would render as "+
				"an ordinary code block rather than a credential chip. Write it as:\n\n%s\n\n"+
				"Take the id from find_credentials or get_credential. There is no "+
				"logos://credential/ link, and the block cannot go inside a table cell.",
			wikimd.CredentialFenceInfo, wikimd.CredentialShape)
	}
	return refuse(
		"a %s block needs an \"id\" holding the credential's uuid as a string; without "+
			"one it renders as an ordinary code block rather than a chip. Write it as:"+
			"\n\n%s",
		wikimd.CredentialFenceInfo, wikimd.CredentialShape)
}
