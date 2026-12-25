package e2e

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hedgehog-pm/service-tracker/internal/generated/api/common"
)

type Members struct {
	client *Client
	path   string
}

func (c *Client) WorkspaceMembers(id int) Members {
	return Members{client: c, path: "/workspaces/" + strconv.Itoa(id) + "/members"}
}

func (p Project) Members() Members {
	return Members{client: p.client, path: p.path + "/members"}
}

func (m Members) Add(t testing.TB, userID int) {
	t.Helper()

	m.ExpectAddStatus(t, userID, http.StatusNoContent)
}

func (m Members) ExpectAddStatus(t testing.TB, userID, status int) {
	t.Helper()

	m.client.expectStatus(t, http.MethodPost, m.path, common.Member{UserID: userID}, status)
}

func (m Members) Delete(t testing.TB, userID int) {
	t.Helper()

	m.ExpectDeleteStatus(t, userID, http.StatusNoContent)
}

func (m Members) ExpectUsers(t testing.TB, ids ...int) {
	t.Helper()

	response, err := request[common.MemberList](t.Context(), m.client, http.MethodGet, m.path, nil)
	list := requireResponse(t, http.StatusOK, response, err)

	want := make([]common.Member, len(ids))
	for i, id := range ids {
		want[i].UserID = id
	}

	require.ElementsMatch(t, want, list.Items)
}

func (m Members) ExpectDeleteStatus(t testing.TB, userID, status int) {
	t.Helper()

	m.client.expectStatus(t, http.MethodDelete, m.path+"/"+strconv.Itoa(userID), nil, status)
}
