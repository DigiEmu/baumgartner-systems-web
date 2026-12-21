package main

import "html/template"

var studies = []study{
	{
		ID:       "EVAL-001",
		Category: "Synthetic Evaluation",
		Status:   "Published",
		Version:  "0.1",

		Title: "What a Reproducible Hash Can—and Cannot—Establish",

		Summary: "A collaborative synthetic rollback study examining the distinction between integrity verification and claim-specific authorization evidence.",

		Contribution: "Evaluation design and independent evidence review by Nugalaxy.",

		Published:        "2026-12-06",
		PublishedDisplay: "December 6, 2026",

		Organisations: []string{"DigiEmu", "Nugalaxy"},
		Contributors:  []string{"Bruno Baumgartner", "Sara Mohseni"},

		ArticleURL: "/articles/eval-001-reproducible-hash-evidence/",
		CTALabel:   "Read case study →",

		PublicVisibility: true,
	},
	{
		ID:       "BDI-VAID-CS-001",
		Slug:     "vaid-digiemu-phase-0",
		Category: "Phase 0 Technical Case Study",
		Status:   "Published",
		Version:  "0.2",

		Title:    "VAID × DigiEmu — Authorisation, Revocation and Independent Verification",
		Subtitle: "Phase 0 Technical Case Study",

		Summary: "A Phase 0 technical case study examining whether preserved evidence can establish authority at the relevant time across the VAID, SYNTHERA and DigiEmu interoperability boundary.",

		Attribution: "Baumgartner Digital Infrastructure × Solara Associates",

		Baseline: "v0.5.1",

		Revised:        "2026-12-18",
		RevisedDisplay: "18 December 2026",

		Organisations: []string{"Baumgartner Digital Infrastructure", "Solara Associates"},
		Contributors:  []string{"Allan Smeyatsky", "Bruno Baumgartner"},

		ArticleURL: "/studies/vaid-digiemu-phase-0/",
		CTALabel:   "Read study →",

		MetaTitle: "VAID × DigiEmu Phase 0 Case Study | Baumgartner Digital Infrastructure",

		MetaDescription: "A Phase 0 technical case study examining whether preserved evidence can establish authority at the relevant time across the VAID, SYNTHERA and DigiEmu interoperability boundary.",

		PublicVisibility: true,

		Sections: []articleSection{
			{
				Title: "Overview",
				Paragraphs: []string{
					"Phase 0 examined whether an independent verifier could assess evidence of an authorisation decision while the authorisation system retained control over execution.",
					"The central question was whether the available evidence could show that an agent had authority to act at the relevant time, including when someone later revoked its credential.",
				},
			},
			{
				Title: "The roles in Phase 0",
				HTML: template.HTML(`<div class="study-roles">
  <div class="study-role">
    <h3>VAID</h3>
    <p>The open verifiable credential and its rules for narrowing delegated authority and revoking credentials.</p>
  </div>
  <div class="study-role">
    <h3>SYNTHERA</h3>
    <p>The authorisation runtime, gateway and operational authority model, including the context in which actions occur.</p>
  </div>
  <div class="study-role">
    <h3>DigiEmu</h3>
    <p>Independent evaluation of the evidence made available for review and the production of a structured verification result.</p>
  </div>
</div>`),
			},
			{
				Title: "The verification problem",
				Paragraphs: []string{
					"At execution time, the runtime asks whether this actor may perform this action now. A later reviewer asks what the preserved evidence can establish about authority at that earlier moment.",
					"Revocation makes the distinction concrete. A credential may be revoked today even though the agent had authority when it acted. A retrospective assessment therefore needs evidence of the order of events.",
					"The study did not attempt to reproduce SYNTHERA, replace its authorisation model, or establish a production integration.",
				},
			},
			{
				Title: "Phase 0 architecture",
				Paragraphs: []string{
					"The SYNTHERA runtime and gateway handle operational authorisation. DigiEmu evaluates the evidence available across the agreed interoperability boundary. The verifier can assess a claim without controlling the system that performed the action.",
					"This separation makes the supporting records important. Each conclusion must follow from evidence the reviewer can inspect. A reviewer cannot fill gaps by assuming how the runtime behaved.",
				},
			},
			{
				Title: "Verification outcomes",
				HTML: template.HTML(`<p>These four terms describe two different questions in the case study. PASS and FAIL concern verification. REVOKED and INSUFFICIENT_EVIDENCE concern the assessment of authority. The table describes selected outcomes.</p>
<div class="study-table-wrap" tabindex="0" role="region" aria-label="Verification outcome meanings">
  <table class="study-table">
    <thead>
      <tr>
        <th scope="col">Outcome</th>
        <th scope="col">Meaning</th>
      </tr>
    </thead>
    <tbody>
      <tr>
        <td><span class="outcome outcome--pass">PASS</span></td>
        <td>The evidence passed the relevant verification checks. A signed request can pass even if the credential was revoked.</td>
      </tr>
      <tr>
        <td><span class="outcome outcome--fail">FAIL</span></td>
        <td>The evidence failed a declared check, such as verification of the request signature.</td>
      </tr>
      <tr>
        <td><span class="outcome outcome--insufficient">INSUFFICIENT_EVIDENCE</span></td>
        <td>The available evidence could not establish the authority claim in either direction.</td>
      </tr>
      <tr>
        <td><span class="outcome outcome--revoked">REVOKED</span></td>
        <td>The evidence establishes that revocation took effect before the action under review.</td>
      </tr>
    </tbody>
  </table>
</div>
<p>A successful signature check can coexist with an unresolved authority assessment. A conclusion of REVOKED requires evidence about the relevant time.</p>`),
			},
			{
				Title: "Scenario A — revocation precedes the action",
				HTML: template.HTML(`<p><span class="outcome outcome--revoked">Expected assessment in the synthetic vector — REVOKED</span></p>
<p>The generator constructs this scenario with revocation first. Its expected assessment uses that known sequence. An independent reviewer could reach the same conclusion if the preserved evidence established that the revocation took effect before the action.</p>`),
			},
			{
				Title: "Scenario B — the action occurs first, but the order is unavailable",
				HTML: template.HTML(`<p><span class="outcome outcome--insufficient">Expected assessment in the synthetic vector — INSUFFICIENT_EVIDENCE</span></p>
<p>A credential that was revoked after the action yields the same later status as one revoked beforehand. In this scenario, the status check alone leaves the authority at the time of action unresolved.</p>`),
			},
			{
				Title: "Scenario B — interpretation of the expected result",
				Paragraphs: []string{
					"The Phase 0 synthetic reference store returned status without a revocation time, so historical ordering could not always be established from the status response alone, and the verifier correctly reported INSUFFICIENT_EVIDENCE rather than inferring an ordering it could not demonstrate. Exposing a revocation time that a verifier can independently check, so action-versus-revocation ordering can be reconstructed, is an open interoperability item rather than a solved capability on either side today.",
					"The public vector records this as Solara's expected assessment for the synthetic scenario. It contains no independent DigiEmu execution trace.",
				},
			},
			{
				Title: "Temporal evidence as an interoperability requirement",
				Paragraphs: []string{
					"A reviewer must be able to link the recorded action to the effective revocation of the same credential.",
					"Solara reports that SYNTHERA explored RFC 3161 timestamping at staging level only. A timestamp can establish that a record existed by a particular time.",
					"A public transparency log could also document entry order. Whether either mechanism can establish the actual order of the two events depends on how the records bind to them. This remains an open interoperability question.",
				},
			},
			{
				Title: "Reference implementation and test execution",
				Paragraphs: []string{
					"The interoperability review used working baseline v0.5.1. The public historical record preserves the earlier v0.1 draft. The two versions serve different purposes.",
					"Baumgartner Digital Infrastructure reported that 59 of 59 reference demo tests passed. This figure concerns the synthetic demo suite. It provides no independent reproduction of the eight published VAID vectors or evidence of production readiness.",
				},
			},
			{
				Title: "What Phase 0 established",
				Points: []string{
					"Operational authorisation and independent verification can remain separate.",
					"PASS, FAIL, INSUFFICIENT_EVIDENCE and REVOKED have distinct meanings.",
					"Current status alone cannot establish historical authority in these two scenarios.",
					"A verification result should make missing evidence visible.",
					"Interoperability requires agreement on the meaning and format of evidence.",
				},
			},
			{
				Title: "What Phase 0 did not establish",
				Points: []string{
					"Independent reproduction of VAID or SYNTHERA.",
					"Independent reproduction of DigiEmu by VAID.",
					"Production deployment or production integration.",
					"Certification, accreditation or regulatory approval.",
					"Universal correctness of either architecture.",
					"Factual truth beyond the declared verification boundary.",
					"Complete temporal ordering where the required evidence was absent.",
				},
			},
			{
				Title: "Methodological independence",
				Paragraphs: []string{
					"Solara Associates retains responsibility for SYNTHERA's authorisation architecture and operational semantics. Baumgartner Digital Infrastructure retains responsibility for DigiEmu and its independent verification methodology.",
					"The collaboration examined a specific question. What evidence must cross the boundary between the systems for an independent verifier to justify a claim?",
				},
			},
			{
				Title: "Phase 0 outcome",
				Paragraphs: []string{
					"The synthetic scenarios illustrate how one system can decide whether an action may proceed while another evaluates the available records later. A reviewer can verify a signature and still lack sufficient evidence to establish authority at the moment of action.",
					"The joint work concluded with Phase 0. The open question is how to make the effective time of revocation independently verifiable in relation to an action.",
				},
			},
			{
				Title: "Attribution",
				HTML: template.HTML(`<dl class="study-attribution">
  <dt>VAID</dt>
  <dd>The open verifiable credential and its attenuation and revocation model.</dd>
  <dt>SYNTHERA</dt>
  <dd>The authorisation runtime, gateway and operational authority model.</dd>
  <dt>Baumgartner Digital Infrastructure / DigiEmu</dt>
  <dd>Independent verification methodology, verifier implementation and verification-result modelling.</dd>
</dl>
<h3 class="study-attribution__subheading">Individual attribution</h3>
<dl class="study-attribution">
  <dt>Allan Smeyatsky</dt>
  <dd>Solara Associates</dd>
  <dt>Bruno Baumgartner</dt>
  <dd>Baumgartner Digital Infrastructure, DigiEmu Verification Framework</dd>
</dl>`),
			},
			{
				Title: "Public technical references",
				Paragraphs: []string{
					"Solara's Phase 0 record contains the historical draft, generator and eight synthetic test vectors. The expected values originate from the VAID side. The separate reference demo test count comes from Baumgartner Digital Infrastructure's project records.",
				},
				Links: []contentLink{
					{
						Label: "VAID × DigiEmu Phase 0 historical record",
						URL:   "https://github.com/solara-associates/vaid/tree/c2730c79bd8dc842406642d1042e8dbcd9492f9f/docs/digiemu-interop/phase0",
					},
					{
						Label: "Publication commit c2730c7",
						URL:   "https://github.com/solara-associates/vaid/commit/c2730c79bd8dc842406642d1042e8dbcd9492f9f",
					},
					{
						Label: "Synthetic test vectors and proposed outcomes",
						URL:   "https://github.com/solara-associates/vaid/tree/c2730c79bd8dc842406642d1042e8dbcd9492f9f/docs/digiemu-interop/phase0/vectors",
					},
					{
						Label: "RFC 3161 — Time-Stamp Protocol",
						URL:   "https://www.rfc-editor.org/rfc/rfc3161",
					},
				},
			},
		},
	},
}
