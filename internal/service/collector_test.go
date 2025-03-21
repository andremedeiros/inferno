package service_test

import (
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	v1profiles "go.opentelemetry.io/proto/otlp/collector/profiles/v1development"
	"google.golang.org/protobuf/proto"

	"github.com/andremedeiros/inferno/internal/repository"
	"github.com/andremedeiros/inferno/internal/repository/postgres"
	"github.com/andremedeiros/inferno/internal/service"
	"github.com/andremedeiros/inferno/internal/testutil"
)

func TestCollector_Import(t *testing.T) {
	t.Parallel()

	pool, tx := testutil.SetupDatabase(t)

	hostRepository := postgres.NewHost(pool, pool)
	executableRepository := postgres.NewExecutable(pool, pool)
	profileRepository := postgres.NewProfile(pool, pool)
	locationRepository := postgres.NewLocation(pool, pool)
	sampleRepository := postgres.NewSample(pool, pool)

	svc := service.NewCollector(tx, hostRepository, executableRepository, profileRepository, locationRepository, sampleRepository)
	epsr := loadTestProfile(t, "testdata/profile-2025-03-03T19:51:37.280629907Z")

	err := svc.ImportProfile(t.Context(), epsr)
	require.NoError(t, err)

	host, err := hostRepository.FindByHostname(t.Context(), "btln009794")
	require.NoError(t, err)
	require.NotNil(t, host)

	assert.Equal(t, "btln009794", host.Hostname)

	profiles, err := profileRepository.Search(t.Context(), repository.Criteria{"host_id": host.ID})
	require.NoError(t, err)

	assert.Equal(t, 1, len(profiles))

	exe, err := executableRepository.FindByHostIDAndPath(t.Context(), host.ID, "/apps/infra/jdk/jdk180_271_64/bin/java")
	require.NoError(t, err)
	require.NotNil(t, exe)

	assert.Equal(t, "/apps/infra/jdk/jdk180_271_64/bin/java", exe.Path)

	samples, err := sampleRepository.Search(t.Context(), repository.Criteria{"executable_id": exe.ID})
	require.NoError(t, err)

	assert.Len(t, samples, 2)

	sample := samples[1]
	assert.Equal(t, 39054, sample.PID)
	assert.Equal(t, "java", sample.ThreadName)
	assert.Equal(t, "/user.slice/user-0.slice/session-c27.scope", sample.ContainerID)

	location, err := locationRepository.Find(t.Context(), sample.LocationID)
	require.NoError(t, err)

	assert.Equal(t, "IntegerPolynomialP256.java", location.Filename)
	assert.Equal(t, 66, location.Line)
	assert.Equal(t, "void sun.security.util.math.intpoly.IntegerPolynomialP256.carryReduce(long[], long, long, long, long, long, long, long, long, long, long, long, long, long, long, long, long, long, long, long)", location.Function)

	for location.ParentID != uuid.Nil {
		location, err = locationRepository.Find(t.Context(), location.ParentID)
		require.NoError(t, err)

		assert.NotEmpty(t, location.HTLHash)
	}
}

func loadTestProfile(t *testing.T, fixture string) *v1profiles.ExportProfilesServiceRequest {
	t.Helper()

	bb, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatalf("failed to read fixture: %v", err)
	}

	epsr := &v1profiles.ExportProfilesServiceRequest{}
	if err := proto.Unmarshal(bb, epsr); err != nil {
		t.Fatalf("failed to unmarshal fixture: %v", err)
	}

	return epsr
}
