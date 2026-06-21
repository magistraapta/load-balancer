package feature

import (
	"load-balancer-backend/app/facades"
	"load-balancer-backend/tests"
	"testing"
	"github.com/goravel/framework/support/http"


	"github.com/stretchr/testify/suite"
)

type HttpClientUserTestSuite struct {
	suite.Suite
	tests.TestCase
}

func TestHttpClientserTestSuite(t *testing.T) {
	suite.Run(t, &HttpClientUserTestSuite{})
}

func (s *HttpClientUserTestSuite) SetupTest() {
	s.RefreshDatabase()
}

func (s *HttpClientUserTestSuite) TearDownTest() {}


func (s *HttpClientUserTestSuite) TestIndex() {
	response, err := facades.Http().BaseUrl("http://localhost:3000").Get("/users")
	s.Require().NoError(err)
	s.Equal(200, response.Status())
}

func (s *HttpClientUserTestSuite) TestCreateUser() {
	var createdUser struct {
		Data struct {
			Username string
			Email string
			Password string
		}
	}

	body, err := http.NewBody().SetField("username", "alice").SetField("email", "alice@email.com").SetField("password", "user123").Build()
	s.Require().NoError(err)

	resp, err := s.Http(s.T()).WithHeader("Content-Type", body.ContentType()).Post("http://localhost:3000/users", body.Reader())

	s.Require().NoError(err)
	resp.AssertSuccessful()

	s.NoError(resp.Bind(&createdUser))
	s.Equal("alice", createdUser.Data.Username)
	s.Equal("alice@email.com", createdUser.Data.Email)
}
