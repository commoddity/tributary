package model

// DevFakeCaller returns a scripted fake for local kind: fake providers.
func DevFakeCaller(provider, model string) Caller {
	switch model {
	case "fake-utility", "utility":
		return FakeCaller{Fake: NewFake([]FakeStep{
			{Text: `{"rewrites":[],"kinds":[],"topics":[],"sources":[],"language":"","provider":"","document_ids":[]}`, Repeat: true},
		}, nil)}
	default:
		text := "This is a local dev fake answer. Retrieval still runs over the sample corpus; " +
			"configure a paid provider in tributary.yaml for cited answers."
		return FakeCaller{Fake: NewFake([]FakeStep{
			{Text: text, Provider: provider, Model: model, Repeat: true},
		}, nil)}
	}
}
