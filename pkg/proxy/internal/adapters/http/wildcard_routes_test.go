package httphandlers

import (
	"net/http"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/ecr"
	"github.com/aws/aws-sdk-go-v2/service/ecs"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestEncodeWildcardPath(t *testing.T) {
	t.Parallel()

	cases := []struct {
		path string
		want string
		ok   bool
	}{
		{"/ecr/repositories/team/app", "/ecr/repositories/team%2Fapp", true},
		{"/ecr/images/batch-get/team/app", "/ecr/images/batch-get/team%2Fapp", true},
		{"/ecr/images/details/team/app", "/ecr/images/details/team%2Fapp", true},
		{"/ecr/images/team/app", "/ecr/images/team%2Fapp", true},
		{"/ecr/tags/team/app", "/ecr/tags/team%2Fapp", true},
		{"/ecr/repositories/team app/x", "/ecr/repositories/team%20app%2Fx", true},
		{"/ecs/tasks/arn:aws:ecs:us-east-1:123456789012:task/cluster/abc", "/ecs/tasks/arn:aws:ecs:us-east-1:123456789012:task%2Fcluster%2Fabc", true},
		{"/ecs/tasks/arn:aws:ecs:us-east-1:123456789012:task/cluster x", "/ecs/tasks/arn:aws:ecs:us-east-1:123456789012:task%2Fcluster%20x", true},
		{"/ssm/parameters-by-path/app/db/password", "/ssm/parameters-by-path/app%2Fdb%2Fpassword", true},
		{"/ssm/parameters-by-path/app x/y", "/ssm/parameters-by-path/app%20x%2Fy", true},
		{"/ecr/repositories/team", "", false},
		{"/ecs/tasks/stop", "", false},
		{"/health", "", false},
	}
	for _, tc := range cases {
		got, ok := encodeWildcardPath(tc.path)
		assert.Equal(t, tc.ok, ok, "path=%s", tc.path)
		assert.Equal(t, tc.want, got, "path=%s", tc.path)
	}
}

// TestWildcardRoutes_SlashValues locks the generated-router wildcard behavior:
// path values containing "/" must reach the existing handlers intact. A plain
// generated "{param}" route would stop matching at the first slash.
func TestWildcardRoutes_SlashValues(t *testing.T) {
	t.Parallel()

	t.Run("ECR repository name with slash", func(t *testing.T) {
		t.Parallel()
		_, mp, handler := setupECRTest(t)
		mp.EXPECT().DescribeRepositories(mock.Anything, mock.MatchedBy(func(in *ecr.DescribeRepositoriesInput) bool {
			return len(in.RepositoryNames) == 1 && in.RepositoryNames[0] == "team/app"
		})).Return(&ecr.DescribeRepositoriesOutput{}, nil)

		w := performECRRequest(handler, "GET", "/ecr/repositories/team/app", nil)
		assert.Equal(t, http.StatusOK, w.Code, "body=%s", w.Body.String())
	})

	t.Run("ECR mixed escape and raw slash", func(t *testing.T) {
		t.Parallel()
		_, mp, handler := setupECRTest(t)
		mp.EXPECT().DescribeRepositories(mock.Anything, mock.MatchedBy(func(in *ecr.DescribeRepositoriesInput) bool {
			return len(in.RepositoryNames) == 1 && in.RepositoryNames[0] == "team app/x"
		})).Return(&ecr.DescribeRepositoriesOutput{}, nil)

		// httptest sets RawPath because of %20; the raw slash after it must
		// still be escaped from the decoded path before chi routing.
		w := performECRRequest(handler, "GET", "/ecr/repositories/team%20app/x", nil)
		assert.Equal(t, http.StatusOK, w.Code, "body=%s", w.Body.String())
	})

	t.Run("ECR already encoded slash is not double encoded", func(t *testing.T) {
		t.Parallel()
		_, mp, handler := setupECRTest(t)
		mp.EXPECT().DescribeRepositories(mock.Anything, mock.MatchedBy(func(in *ecr.DescribeRepositoriesInput) bool {
			return len(in.RepositoryNames) == 1 && in.RepositoryNames[0] == "team/app"
		})).Return(&ecr.DescribeRepositoriesOutput{}, nil)

		w := performECRRequest(handler, "GET", "/ecr/repositories/team%2Fapp", nil)
		assert.Equal(t, http.StatusOK, w.Code, "body=%s", w.Body.String())
	})

	t.Run("ECS task ARN with slash", func(t *testing.T) {
		t.Parallel()
		const taskARN = "arn:aws:ecs:us-east-1:123456789012:task/cluster/abc"
		_, mp, handler := setupECSTest(t)
		mp.EXPECT().DescribeTasks(mock.Anything, mock.MatchedBy(func(in *ecs.DescribeTasksInput) bool {
			return len(in.Tasks) == 1 && in.Tasks[0] == taskARN
		})).Return(&ecs.DescribeTasksOutput{}, nil)

		w := performECSRequest(handler, "GET", "/ecs/tasks/"+taskARN, nil)
		assert.Equal(t, http.StatusOK, w.Code, "body=%s", w.Body.String())
	})

	t.Run("ECS task ARN mixed escape and raw slash", func(t *testing.T) {
		t.Parallel()
		const taskARN = "arn:aws:ecs:us-east-1:123456789012:task/cluster x"
		_, mp, handler := setupECSTest(t)
		mp.EXPECT().DescribeTasks(mock.Anything, mock.MatchedBy(func(in *ecs.DescribeTasksInput) bool {
			return len(in.Tasks) == 1 && in.Tasks[0] == taskARN
		})).Return(&ecs.DescribeTasksOutput{}, nil)

		w := performECSRequest(handler, "GET",
			"/ecs/tasks/arn%3Aaws%3Aecs%3Aus-east-1%3A123456789012%3Atask/cluster%20x", nil)
		assert.Equal(t, http.StatusOK, w.Code, "body=%s", w.Body.String())
	})

	t.Run("SSM parameter path with slash", func(t *testing.T) {
		t.Parallel()
		mp := mockports.NewSSMPort(t)
		mp.EXPECT().GetParametersByPath(mock.Anything, mock.MatchedBy(func(in *ssm.GetParametersByPathInput) bool {
			return in.Path != nil && *in.Path == "app/db/password"
		})).Return(&ssm.GetParametersByPathOutput{}, nil)
		svc := createMockSvc(t, nil)
		svc.EXPECT().SSM().Return(mp)
		handler := createHandler(svc, createTestVersionService(t))

		w := performRequest(newGeneratedRouter(handler), "GET", "/ssm/parameters-by-path/app/db/password", nil)
		assert.Equal(t, http.StatusOK, w.Code, "body=%s", w.Body.String())
	})

	t.Run("SSM parameter path mixed escape and raw slash", func(t *testing.T) {
		t.Parallel()
		mp := mockports.NewSSMPort(t)
		mp.EXPECT().GetParametersByPath(mock.Anything, mock.MatchedBy(func(in *ssm.GetParametersByPathInput) bool {
			return in.Path != nil && *in.Path == "app x/y"
		})).Return(&ssm.GetParametersByPathOutput{}, nil)
		svc := createMockSvc(t, nil)
		svc.EXPECT().SSM().Return(mp)
		handler := createHandler(svc, createTestVersionService(t))

		w := performRequest(newGeneratedRouter(handler), "GET", "/ssm/parameters-by-path/app%20x/y", nil)
		assert.Equal(t, http.StatusOK, w.Code, "body=%s", w.Body.String())
	})
}
