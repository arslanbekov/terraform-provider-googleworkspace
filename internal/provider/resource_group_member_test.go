// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestResourceGroupMemberCreate_adoptsMemberThatAlreadyExists(t *testing.T) {
	const membersPath = "/admin/directory/v1/groups/group-1/members"
	const member = `{"id":"member-1","email":"jane.doe@example.com","role":"MEMBER","type":"USER",` +
		`"delivery_settings":"ALL_MAIL","etag":"\"etag-1\""}`

	respond := func(req *http.Request, status int, body string) (*http.Response, error) {
		return &http.Response{
			StatusCode: status,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(body)),
			Request:    req,
		}, nil
	}

	client := &apiClient{client: &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		switch {
		case req.Method == http.MethodPost && req.URL.Path == membersPath:
			return respond(req, http.StatusConflict, `{"error":{"code":409,"message":"Member already exists."}}`)
		case req.Method == http.MethodGet && req.Header.Get("If-None-Match") == `"etag-1"`:
			return respond(req, http.StatusNotModified, "")
		case req.Method == http.MethodGet && req.URL.Path == membersPath+"/jane.doe@example.com",
			req.Method == http.MethodGet && req.URL.Path == membersPath+"/member-1":
			return respond(req, http.StatusOK, member)
		}
		return respond(req, http.StatusNotFound, `{"error":{"code":404,"message":"unexpected request"}}`)
	})}}

	d := schema.TestResourceDataRaw(t, resourceGroupMember().Schema, map[string]interface{}{
		"group_id": "group-1",
		"email":    "jane.doe@example.com",
	})

	diags := resourceGroupMemberCreate(context.Background(), d, client)

	if diags.HasError() {
		t.Fatalf("expected the existing member to be adopted, got: %v", diags)
	}
	if got, want := d.Id(), "groups/group-1/members/member-1"; got != want {
		t.Fatalf("expected ID %q, got %q", want, got)
	}
}

func TestAccResourceGroupMember_basic(t *testing.T) {
	t.Parallel()

	domainName := os.Getenv("GOOGLEWORKSPACE_DOMAIN")

	if domainName == "" {
		t.Skip("GOOGLEWORKSPACE_DOMAIN needs to be set to run this test")
	}

	testGroupVals := map[string]interface{}{
		"domainName": domainName,
		"userEmail":  fmt.Sprintf("tf-test-%s", acctest.RandString(10)),
		"groupEmail": fmt.Sprintf("tf-test-%s", acctest.RandString(10)),
		"password":   acctest.RandString(10),
	}

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		CheckDestroy: resource.ComposeTestCheckFunc(
			testAccResourceGroupMemberExists("googleworkspace_group_member.my-group-member"),
		),
		Steps: []resource.TestStep{
			{
				Config: testAccResourceGroupMember_basic(testGroupVals),
			},
			{
				ResourceName:            "googleworkspace_group_member.my-group-member",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"etag"},
			},
		},
	})
}

func TestAccResourceGroupMember_full(t *testing.T) {
	t.Parallel()

	domainName := os.Getenv("GOOGLEWORKSPACE_DOMAIN")

	if domainName == "" {
		t.Skip("GOOGLEWORKSPACE_DOMAIN needs to be set to run this test")
	}

	testGroupVals := map[string]interface{}{
		"domainName": domainName,
		"userEmail":  fmt.Sprintf("tf-test-%s", acctest.RandString(10)),
		"groupEmail": fmt.Sprintf("tf-test-%s", acctest.RandString(10)),
		"password":   acctest.RandString(10),
	}

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		CheckDestroy: resource.ComposeTestCheckFunc(
			testAccResourceGroupMemberExists("googleworkspace_group_member.my-group-member"),
		),
		Steps: []resource.TestStep{
			{
				Config: testAccResourceGroupMember_full(testGroupVals),
			},
			{
				ResourceName:            "googleworkspace_group_member.my-group-member",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"etag"},
			},
			{
				Config: testAccResourceGroupMember_fullUpdate(testGroupVals),
			},
			{
				ResourceName:            "googleworkspace_group_member.my-group-member",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"etag"},
			},
		},
	})
}

func testAccResourceGroupMemberExists(resource string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resource]
		if !ok {
			return fmt.Errorf("%s key not found in state", resource)
		}

		client, err := googleworkspaceTestClient()
		if err != nil {
			return err
		}

		directoryService, diags := client.NewDirectoryService()
		if diags.HasError() {
			return fmt.Errorf("Error creating directory service %+v", diags)
		}

		membersService, diags := GetMembersService(directoryService)
		if diags.HasError() {
			return fmt.Errorf("Error getting group members service %+v", diags)
		}

		parts := strings.Split(rs.Primary.ID, "/")

		// id is of format "groups/<group_id>/members/<member_id>"
		if len(parts) != 4 {
			return fmt.Errorf("Group Member Id (%s) is not of the correct format (groups/<group_id>/members/<member_id>)", rs.Primary.ID)
		}

		_, err = membersService.Get(parts[1], parts[3]).Do()
		if err == nil {
			return fmt.Errorf("Group Member still exists (%s)", rs.Primary.ID)
		}

		return nil
	}
}

func testAccResourceGroupMember_basic(testGroupVals map[string]interface{}) string {
	return Nprintf(`
resource "googleworkspace_group" "my-group" {
  email = "%{groupEmail}@%{domainName}"
}

resource "googleworkspace_user" "my-new-user" {
  primary_email = "%{userEmail}@%{domainName}"
  password = "%{password}"

  name {
    family_name = "Scott"
    given_name = "Michael"
  }
}

resource "googleworkspace_group_member" "my-group-member" {
  group_id = googleworkspace_group.my-group.id
  email = googleworkspace_user.my-new-user.primary_email
}
`, testGroupVals)
}

func testAccResourceGroupMember_full(testGroupVals map[string]interface{}) string {
	return Nprintf(`
resource "googleworkspace_group" "my-group" {
  email = "%{groupEmail}@%{domainName}"
}

resource "googleworkspace_user" "my-new-user" {
  primary_email = "%{userEmail}@%{domainName}"
  password = "%{password}"

  name {
    family_name = "Scott"
    given_name = "Michael"
  }
}

resource "googleworkspace_group_member" "my-group-member" {
  group_id = googleworkspace_group.my-group.id
  email = googleworkspace_user.my-new-user.primary_email

  role = "MANAGER"
  type = "USER"
  delivery_settings = "ALL_MAIL"
}
`, testGroupVals)
}

func testAccResourceGroupMember_fullUpdate(testGroupVals map[string]interface{}) string {
	return Nprintf(`
resource "googleworkspace_group" "my-group" {
  email = "%{groupEmail}@%{domainName}"
}

resource "googleworkspace_user" "my-new-user" {
  primary_email = "%{userEmail}@%{domainName}"
  password = "%{password}"

  name {
    family_name = "Scott"
    given_name = "Michael"
  }
}

resource "googleworkspace_group_member" "my-group-member" {
  group_id = googleworkspace_group.my-group.id
  email = googleworkspace_user.my-new-user.primary_email

  role = "OWNER"
  type = "USER"
  delivery_settings = "DAILY"
}
`, testGroupVals)
}
