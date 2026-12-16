package contracts

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

type stubControl struct {
	submitted []Inbound
	picked    []string
}

func (s *stubControl) Dispatch(context.Context, []string) (Result, error) { return Result{}, nil }

func (s *stubControl) Create(context.Context, CreateSession) (Result, error) { return Result{}, nil }

func (s *stubControl) Close(context.Context, string, bool) (Result, error) { return Result{}, nil }
func (s *stubControl) Sessions() []SessionInfo                             { return nil }
func (s *stubControl) Scrollback(string) []ScrollbackLine                  { return nil }
func (s *stubControl) Resume(string) error                                 { return nil }
func (s *stubControl) Interrupt(string) bool                               { return false }
func (s *stubControl) Submit(_ string, in Inbound) bool {
	s.submitted = append(s.submitted, in)
	return true
}

func (s *stubControl) Send(_ context.Context, _ string, in Inbound) error {
	s.submitted = append(s.submitted, in)
	return nil
}

func (s *stubControl) Pick(_, value string) bool                { s.picked = append(s.picked, value); return true }
func (s *stubControl) Repos(context.Context) ([]RepoRef, error) { return nil, nil }

var _ SessionControl = (*stubControl)(nil)

func TestSubmitCarriesAttachments(t *testing.T) {
	var ctrl SessionControl = &stubControl{}
	ok := ctrl.Submit("s1", Inbound{
		Conversation: Conversation{Gateway: "discord", ID: "c1"},
		Author:       "leo",
		Text:         "fix this",
		Attachments:  []Attachment{{Filename: "shot.png", URL: "https://cdn/x.png"}},
	})
	if !ok {
		t.Fatal("Submit reported no live session")
	}
	stub, isStub := ctrl.(*stubControl)
	if !isStub {
		t.Fatalf("control is %T, want *stubControl", ctrl)
	}
	got := stub.submitted
	if len(got) != 1 || len(got[0].Attachments) != 1 || got[0].Attachments[0].Filename != "shot.png" {
		t.Fatalf("attachments did not survive the seam: %+v", got)
	}
}

func TestCreateSessionAdoptsAChannel(t *testing.T) {
	spec := CreateSession{Name: "ch-123", ChannelID: "123"}
	if spec.ChannelID != "123" {
		t.Fatalf("ChannelID = %q, want 123", spec.ChannelID)
	}
}

func TestRepoRefDistinguishesLocalFromRemote(t *testing.T) {
	local := RepoRef{Name: "herrscher", Description: "workspace", Local: true}
	remote := RepoRef{Name: "Herrscherd/dctl", Description: "github"}
	if !local.Local || remote.Local {
		t.Fatalf("Local flag wrong: %+v %+v", local, remote)
	}
}

func TestInboundCarriesAuthorID(t *testing.T) {
	in := Inbound{Author: "leo", AuthorID: "42"}
	if in.AuthorID != "42" {
		t.Fatalf("AuthorID = %q, want 42", in.AuthorID)
	}
}

func TestSessionInfoCarriesIncarnation(t *testing.T) {
	const want = "session-42-v3"
	info := SessionInfo{Incarnation: want}
	if info.Incarnation != want {
		t.Fatalf("Incarnation = %q, want %q", info.Incarnation, want)
	}
}

func TestSessionInfoWritesTitleOnlyWhenSet(t *testing.T) {
	withTitle, err := json.Marshal(SessionInfo{Name: "s1", Title: "Refacto du routage"})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if !strings.Contains(string(withTitle), `"Title":"Refacto du routage"`) {
		t.Fatalf("wire JSON = %s, want the title key", withTitle)
	}
	withoutTitle, err := json.Marshal(SessionInfo{Name: "s1"})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(withoutTitle, &keys); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if _, present := keys["Title"]; present {
		t.Fatalf("wire JSON = %s, want no Title key", withoutTitle)
	}
}

func TestSessionInfoRoundTripsAPullRequest(t *testing.T) {
	info := SessionInfo{
		Name: "s1",
		PullRequest: SessionPullRequest{
			Number: 7,
			State:  PullRequestMerged,
			Draft:  false,
			URL:    "https://github.com/Herrscherd/herrscher-contracts/pull/7",
		},
	}
	encoded, err := json.Marshal(info)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if !strings.Contains(string(encoded), `"PullRequest":{"Number":7,"State":"merged","Draft":false,"URL":"https://github.com/Herrscherd/herrscher-contracts/pull/7"}`) {
		t.Fatalf("wire JSON = %s, want the pull request in its text form", encoded)
	}
	var back SessionInfo
	if err := json.Unmarshal(encoded, &back); err != nil {
		t.Fatalf("json.Unmarshal(%s) error = %v", encoded, err)
	}
	if back.PullRequest != info.PullRequest {
		t.Fatalf("PullRequest = %+v, want %+v", back.PullRequest, info.PullRequest)
	}
}

func TestSessionInfoRoundTripsWithoutAPullRequest(t *testing.T) {
	info := SessionInfo{Name: "s1"}
	encoded, err := json.Marshal(info)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if strings.Contains(string(encoded), "PullRequest") {
		t.Fatalf("wire JSON = %s, want no PullRequest key", encoded)
	}
	var back SessionInfo
	if err := json.Unmarshal(encoded, &back); err != nil {
		t.Fatalf("json.Unmarshal(%s) error = %v", encoded, err)
	}
	if back.PullRequest != (SessionPullRequest{}) {
		t.Fatalf("PullRequest = %+v, want the zero value", back.PullRequest)
	}
}

func TestDecodeRefusesAPullRequestWithoutAState(t *testing.T) {
	var info SessionInfo
	err := json.Unmarshal([]byte(`{"PullRequest":{"Number":7}}`), &info)
	if !errors.Is(err, ErrInvalidSessionPullRequest) || !errors.Is(err, ErrUnknownPullRequestState) {
		t.Fatalf("json.Unmarshal() error = %v, want ErrInvalidSessionPullRequest and ErrUnknownPullRequestState", err)
	}
}

func TestDecodeRefusesANonPositiveNumberWithAState(t *testing.T) {
	for _, payload := range []string{
		`{"PullRequest":{"Number":-3,"State":"open"}}`,
		`{"PullRequest":{"Number":0,"State":"open"}}`,
	} {
		var info SessionInfo
		if err := json.Unmarshal([]byte(payload), &info); !errors.Is(err, ErrInvalidSessionPullRequest) {
			t.Errorf("json.Unmarshal(%s) error = %v, want ErrInvalidSessionPullRequest", payload, err)
		}
	}
}

func TestEncodeRefusesANumberZeroWithFields(t *testing.T) {
	for _, pr := range []SessionPullRequest{
		{State: PullRequestOpen},
		{URL: "https://example.invalid/pull/0"},
	} {
		if _, err := json.Marshal(pr); !errors.Is(err, ErrInvalidSessionPullRequest) {
			t.Errorf("json.Marshal(%+v) error = %v, want ErrInvalidSessionPullRequest", pr, err)
		}
	}
}

func TestEncodeRefusesANegativeNumber(t *testing.T) {
	_, err := json.Marshal(SessionPullRequest{Number: -3, State: PullRequestOpen})
	if !errors.Is(err, ErrInvalidSessionPullRequest) {
		t.Fatalf("json.Marshal() error = %v, want ErrInvalidSessionPullRequest", err)
	}
}

func TestSessionInfoDecodesAnOlderPayloadWithoutPullRequest(t *testing.T) {
	var info SessionInfo
	if err := json.Unmarshal([]byte(`{"Name":"s1","Backend":"alpha"}`), &info); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if info.Name != "s1" || info.PullRequest != (SessionPullRequest{}) {
		t.Fatalf("decoded = %+v, want the name and no pull request", info)
	}
}

func TestSessionInfoRefusesAnUnknownPullRequestState(t *testing.T) {
	var info SessionInfo
	err := json.Unmarshal([]byte(`{"PullRequest":{"Number":7,"State":"draft"}}`), &info)
	if !errors.Is(err, ErrInvalidSessionPullRequest) || !errors.Is(err, ErrUnknownPullRequestState) {
		t.Fatalf("json.Unmarshal() error = %v, want ErrInvalidSessionPullRequest and ErrUnknownPullRequestState", err)
	}
}

func TestSessionPullRequestRefusesToMarshalAStateless(t *testing.T) {
	_, err := json.Marshal(SessionPullRequest{Number: 7, URL: "https://example.invalid/pull/7"})
	if !errors.Is(err, ErrInvalidSessionPullRequest) || !errors.Is(err, ErrUnknownPullRequestState) {
		t.Fatalf("json.Marshal() error = %v, want ErrInvalidSessionPullRequest and ErrUnknownPullRequestState", err)
	}
}

func TestSessionPullRequestZeroValueEncodesAsNullAndDecodesBack(t *testing.T) {
	encoded, err := json.Marshal(SessionPullRequest{})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if string(encoded) != "null" {
		t.Fatalf("wire JSON = %s, want null", encoded)
	}
	var back SessionPullRequest
	if err := json.Unmarshal(encoded, &back); err != nil {
		t.Fatalf("json.Unmarshal(%s) error = %v", encoded, err)
	}
	if back != (SessionPullRequest{}) {
		t.Fatalf("decoded = %+v, want the zero value", back)
	}
}

func TestSessionPullRequestZeroValueInASliceRoundTrips(t *testing.T) {
	encoded, err := json.Marshal([]SessionPullRequest{{}})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	var back []SessionPullRequest
	if err := json.Unmarshal(encoded, &back); err != nil {
		t.Fatalf("json.Unmarshal(%s) error = %v", encoded, err)
	}
	if len(back) != 1 || back[0] != (SessionPullRequest{}) {
		t.Fatalf("decoded = %+v from %s, want one zero value", back, encoded)
	}
}

func TestSessionPullRequestDecodeOfAnUnknownStateMatchesBothSentinels(t *testing.T) {
	var pr SessionPullRequest
	err := json.Unmarshal([]byte(`{"Number":3,"State":"draft"}`), &pr)
	if !errors.Is(err, ErrInvalidSessionPullRequest) || !errors.Is(err, ErrUnknownPullRequestState) {
		t.Fatalf("json.Unmarshal() error = %v, want ErrInvalidSessionPullRequest and ErrUnknownPullRequestState", err)
	}
}

func decodeKeys(t *testing.T, encoded []byte) map[string]json.RawMessage {
	t.Helper()
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &keys); err != nil {
		t.Fatalf("json.Unmarshal(%s) error = %v", encoded, err)
	}
	return keys
}

func TestSessionInfoWritesIssueKeysWhenLinked(t *testing.T) {
	info := SessionInfo{Name: "s1", Issue: SessionIssue{Number: 276, Checked: 3, Total: 8}}
	encoded, err := json.Marshal(info)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	issue, present := decodeKeys(t, encoded)["Issue"]
	if !present {
		t.Fatalf("wire JSON = %s, want an Issue key", encoded)
	}
	issueKeys := decodeKeys(t, issue)
	for _, key := range []string{"Number", "Checked", "Total"} {
		if _, present := issueKeys[key]; !present {
			t.Fatalf("Issue = %s, want a %s key", issue, key)
		}
	}
	var back SessionInfo
	if err := json.Unmarshal(encoded, &back); err != nil {
		t.Fatalf("json.Unmarshal(%s) error = %v", encoded, err)
	}
	if back.Issue != info.Issue {
		t.Fatalf("Issue = %+v, want %+v", back.Issue, info.Issue)
	}
}

func TestSessionInfoWritesNoIssueKeyWithoutAnIssue(t *testing.T) {
	encoded, err := json.Marshal(SessionInfo{Name: "s1"})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if _, present := decodeKeys(t, encoded)["Issue"]; present {
		t.Fatalf("wire JSON = %s, want no Issue key", encoded)
	}
}

func TestSessionInfoWritesChecksKeyOnlyWhenKnown(t *testing.T) {
	known := SessionInfo{Name: "s1", PullRequest: SessionPullRequest{Number: 286, State: PullRequestOpen, URL: "https://example.invalid/pull/286", Checks: ChecksPassed}}
	encoded, err := json.Marshal(known)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	pull := decodeKeys(t, decodeKeys(t, encoded)["PullRequest"])
	checks, present := pull["Checks"]
	if !present {
		t.Fatalf("PullRequest = %s, want a Checks key", encoded)
	}
	var text string
	if err = json.Unmarshal(checks, &text); err != nil {
		t.Fatalf("json.Unmarshal(%s) error = %v", checks, err)
	}
	if text != "passed" {
		t.Fatalf("Checks = %q, want %q", text, "passed")
	}

	unknown := SessionInfo{Name: "s1", PullRequest: SessionPullRequest{Number: 286, State: PullRequestOpen, URL: "https://example.invalid/pull/286"}}
	encoded, err = json.Marshal(unknown)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if _, present := decodeKeys(t, decodeKeys(t, encoded)["PullRequest"])["Checks"]; present {
		t.Fatalf("wire JSON = %s, want no Checks key while the checks are unknown", encoded)
	}
}

func TestSessionPullRequestRoundTripsItsChecks(t *testing.T) {
	info := SessionInfo{Name: "s1", PullRequest: SessionPullRequest{Number: 286, State: PullRequestOpen, Checks: ChecksFailed}}
	encoded, err := json.Marshal(info)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	var back SessionInfo
	if err := json.Unmarshal(encoded, &back); err != nil {
		t.Fatalf("json.Unmarshal(%s) error = %v", encoded, err)
	}
	if back.PullRequest.Checks != ChecksFailed {
		t.Fatalf("Checks = %v, want %v", back.PullRequest.Checks, ChecksFailed)
	}
}

func TestDecodeRefusesAPullRequestWithUnknownChecks(t *testing.T) {
	var info SessionInfo
	err := json.Unmarshal([]byte(`{"PullRequest":{"Number":7,"State":"open","Checks":"green"}}`), &info)
	if !errors.Is(err, ErrInvalidSessionPullRequest) || !errors.Is(err, ErrUnknownChecksState) {
		t.Fatalf("json.Unmarshal() error = %v, want ErrInvalidSessionPullRequest and ErrUnknownChecksState", err)
	}
}

func TestSessionInfoRefusesAnIssueWithMoreCheckedThanTotal(t *testing.T) {
	_, err := json.Marshal(SessionInfo{Name: "s1", Issue: SessionIssue{Number: 276, Checked: 9, Total: 8}})
	if !errors.Is(err, ErrInvalidSessionIssue) {
		t.Fatalf("json.Marshal() error = %v, want ErrInvalidSessionIssue", err)
	}
}

func TestDecodeRefusesAnIssueWithoutANumber(t *testing.T) {
	var info SessionInfo
	err := json.Unmarshal([]byte(`{"Issue":{"Number":0,"Checked":1,"Total":2}}`), &info)
	if !errors.Is(err, ErrInvalidSessionIssue) {
		t.Fatalf("json.Unmarshal() error = %v, want ErrInvalidSessionIssue", err)
	}
}

func TestDecodeRefusesAnEmptyNullOrUnknownChecksText(t *testing.T) {
	for _, checks := range []string{`""`, `null`, `"unknown"`} {
		var info SessionInfo
		err := json.Unmarshal([]byte(`{"PullRequest":{"Number":7,"State":"open","Checks":`+checks+`}}`), &info)
		if !errors.Is(err, ErrInvalidSessionPullRequest) || !errors.Is(err, ErrUnknownChecksState) {
			t.Errorf("Checks = %s: json.Unmarshal() error = %v, want ErrInvalidSessionPullRequest and ErrUnknownChecksState", checks, err)
		}
	}
}

func TestDecodeReadsAnAbsentChecksKeyAsUnknown(t *testing.T) {
	var info SessionInfo
	if err := json.Unmarshal([]byte(`{"PullRequest":{"Number":7,"State":"open"}}`), &info); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if info.PullRequest.Checks != ChecksUnknown {
		t.Fatalf("Checks = %v, want %v", info.PullRequest.Checks, ChecksUnknown)
	}
}

func TestEncodeRefusesAnUnknownChecksState(t *testing.T) {
	_, err := json.Marshal(SessionInfo{Name: "s1", PullRequest: SessionPullRequest{Number: 7, State: PullRequestOpen, Checks: ChecksState(9)}})
	if !errors.Is(err, ErrInvalidSessionPullRequest) || !errors.Is(err, ErrUnknownChecksState) {
		t.Fatalf("json.Marshal() error = %v, want ErrInvalidSessionPullRequest and ErrUnknownChecksState", err)
	}
}

func TestSessionIssueAcceptsEveryBoxChecked(t *testing.T) {
	info := SessionInfo{Name: "s1", Issue: SessionIssue{Number: 276, Checked: 8, Total: 8}}
	encoded, err := json.Marshal(info)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	var back SessionInfo
	if err := json.Unmarshal(encoded, &back); err != nil {
		t.Fatalf("json.Unmarshal(%s) error = %v", encoded, err)
	}
	if back.Issue != info.Issue {
		t.Fatalf("Issue = %+v, want %+v", back.Issue, info.Issue)
	}
}

func TestSessionIssueAcceptsANumberWithoutBoxes(t *testing.T) {
	info := SessionInfo{Name: "s1", Issue: SessionIssue{Number: 5}}
	encoded, err := json.Marshal(info)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	var back SessionInfo
	if err := json.Unmarshal(encoded, &back); err != nil {
		t.Fatalf("json.Unmarshal(%s) error = %v", encoded, err)
	}
	if back.Issue != info.Issue {
		t.Fatalf("Issue = %+v, want %+v", back.Issue, info.Issue)
	}
}

func TestSessionIssueRefusesAnInvalidCount(t *testing.T) {
	tests := []struct {
		name  string
		issue SessionIssue
	}{
		{name: "negative number", issue: SessionIssue{Number: -3}},
		{name: "negative checked", issue: SessionIssue{Number: 276, Checked: -1, Total: 8}},
		{name: "checked above total", issue: SessionIssue{Number: 276, Checked: 9, Total: 8}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := json.Marshal(SessionInfo{Name: "s1", Issue: tt.issue})
			if !errors.Is(err, ErrInvalidSessionIssue) {
				t.Fatalf("json.Marshal() error = %v, want ErrInvalidSessionIssue", err)
			}
		})
	}
}

func TestDecodeRefusesAnInvalidIssueCount(t *testing.T) {
	tests := []struct {
		name    string
		payload string
	}{
		{name: "negative number", payload: `{"Number":-3,"Checked":0,"Total":0}`},
		{name: "negative checked", payload: `{"Number":276,"Checked":-1,"Total":8}`},
		{name: "checked above total", payload: `{"Number":276,"Checked":9,"Total":8}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var info SessionInfo
			err := json.Unmarshal([]byte(`{"Issue":`+tt.payload+`}`), &info)
			if !errors.Is(err, ErrInvalidSessionIssue) {
				t.Fatalf("json.Unmarshal() error = %v, want ErrInvalidSessionIssue", err)
			}
		})
	}
}
