package service_test

import (
	"fmt"
	"os"
	"path"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/proto/otlp/collector/profiles/v1development"
	"google.golang.org/protobuf/proto"

	"github.com/andremedeiros/inferno/internal/model"
	"github.com/andremedeiros/inferno/internal/repository/postgres"
	"github.com/andremedeiros/inferno/internal/service"
	"github.com/andremedeiros/inferno/internal/testutil"
)

var (
	beginningOfTime = time.Unix(0, 0)
	now             = time.Now()
)

func TestProfile_Ingest(t *testing.T) {
	db, tx := testutil.SetupDatabase(t)

	pr := postgres.NewProfile(db, db)
	sr := postgres.NewSample(db, db)
	lr := postgres.NewLocation(db, db)
	br := postgres.NewBinary(db, db)

	ps := service.NewProfile(tx, pr, sr, lr, br)

	epsr := readTestData(t, "profile-2025-02-28T14:31:43.891155-05:00")

	err := ps.Ingest(t.Context(), epsr.GetResourceProfiles())
	require.NoError(t, err)

	pp, err := pr.GetByHostname(t.Context(), "ebpf-test-vm", beginningOfTime, now)
	require.NoError(t, err)

	assert.Len(t, pp, 1)
}

func TestProfile_GetCalculated(t *testing.T) {
	db, tx := testutil.SetupDatabase(t)

	pr := postgres.NewProfile(db, db)
	sr := postgres.NewSample(db, db)
	lr := postgres.NewLocation(db, db)
	br := postgres.NewBinary(db, db)

	ps := service.NewProfile(tx, pr, sr, lr, br)

	epsr := readTestData(t, "profile-2025-02-28T14:31:43.891155-05:00")

	err := ps.Ingest(t.Context(), epsr.GetResourceProfiles())
	require.NoError(t, err)

	cls, err := ps.GetCalculated(t.Context(), beginningOfTime, now)
	require.NoError(t, err)

	assert.NotEmpty(t, cls)
	for _, cl := range cls {
		dump(cl, 0)
	}
}

func readTestData(t *testing.T, fixture string) *v1development.ExportProfilesServiceRequest {
	t.Helper()

	uri := path.Join("testdata", fixture)

	bb, err := os.ReadFile(uri)
	if err != nil {
		t.Fatalf("could not read testdata from %s: %v", uri, err)
	}

	epsr := &v1development.ExportProfilesServiceRequest{}
	if err := proto.Unmarshal(bb, epsr); err != nil {
		t.Fatalf("could not unmarshal testdata: %v", err)
	}

	return epsr
}

func dump(node model.CalculatedLocationNode, indent int) {
	fmt.Printf("%s%s (%s)\n", strings.Repeat(" ", indent*4), node.Location.Binary.Path, node.Location.Function)
	for _, child := range node.Children {
		dump(child, indent+1)
	}
}
