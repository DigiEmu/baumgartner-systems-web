package main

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

		PublicVisibility: true,
	},
}
