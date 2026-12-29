package backend

type resumableStub struct{ tok string }

func (r resumableStub) ResumeToken() string { return r.tok }

var _ ResumeAware = resumableStub{tok: "abc"}
