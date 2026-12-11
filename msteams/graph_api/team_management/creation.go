package teammanagement

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/identifier"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	directoryuser "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/directory_user"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/group"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/team"
	"resty.dev/v3"
)

func groupTemplate(value GroupTemplate) (GroupTemplate, error) {
	for _, known := range []GroupTemplate{OrdinaryGroup, EducationClass, EducationPLC} {
		if strings.EqualFold(string(value), string(known)) {
			return known, nil
		}
	}
	return "", client.ErrRequest
}

func creationVisibility(value CreateRequest) (group.Visibility, error) {
	if value.Template == EducationClass {
		// The cmdlet rejects explicit nonblank values, and its ValidateSet
		// binder rejects blank values. Only omission is valid for EDU_Class.
		if value.Visibility != nil {
			return "", client.ErrRequest
		}
		return group.HiddenMembership, nil
	}
	if value.Visibility == nil {
		return group.Private, nil
	}
	for _, known := range []group.Visibility{group.Private, group.Public, group.HiddenMembership} {
		if strings.EqualFold(string(*value.Visibility), string(known)) {
			return known, nil
		}
	}
	return "", client.ErrRequest
}

func groupCreation(value CreateRequest, alias, owner string) group.CreateRequest {
	visibility, _ := creationVisibility(value) // Validated before any lookup/write.
	request := group.CreateRequest{Properties: group.Properties{DisplayName: &value.DisplayName, Description: value.Description, Classification: value.Classification, MailNickname: &alias, Visibility: &visibility}, GroupTypes: []string{"Unified"}, MailEnabled: true, SecurityEnabled: false, OwnerIDs: []string{owner}, MemberIDs: []string{owner}}
	flags := []string{"ExchangeProvisioningFlags:3552"}
	switch value.Template {
	case EducationClass:
		flags = []string{"ExchangeProvisioningFlags:461", "classAssignments"}
		behaviors := []string{
			"appRoleForSite:8f348934-64be-4bb2-bc16-c54c96789f43:fullcontrol",
			"appRoleForSite:2d4d3d8e-2be3-4bef-9f87-7875a61c29de:fullcontrol",
			"appRoleForSite:13291f5a-59ac-4c59-b0fa-d1632e8f3292:fullcontrol",
			"appRoleForSite:c9a559d2-7aab-4f13-a6ed-e7e9c52aec87:fullcontrol",
			"appRoleForSite:22d27567-b3f0-4dc2-9ec2-46ed368ba538:fullcontrol",
		}
		request.ResourceBehaviorOptions = &behaviors
		request.Extensions = map[string]json.RawMessage{"extension_fe2174665583431c953114ff7268b7b3_Education_ObjectType": json.RawMessage(`"Section"`)}
	case EducationPLC:
		flags = []string{"PLC"}
		behaviors := []string{"appRoleForSite:13291f5a-59ac-4c59-b0fa-d1632e8f3292:fullcontrol", "appRoleForSite:2d4d3d8e-2be3-4bef-9f87-7875a61c29de:fullcontrol"}
		request.ResourceBehaviorOptions = &behaviors
	}
	request.CreationOptions = &flags
	return request
}

// Create resolves an owner, creates a group and teamifies it once. The created
// group remains in the result if teamification fails; recovery belongs to callers.
func (s *Service) Create(ctx context.Context, input CreateRequest) (*ManagedTeam, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	ctx, stop, err := s.start(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer stop()
	input.Template, err = groupTemplate(input.Template)
	if err != nil {
		return nil, nil, err
	}
	if _, err = creationVisibility(input); err != nil {
		return nil, nil, err
	}
	if strings.TrimSpace(input.DisplayName) == "" || input.MailNickname != nil && strings.TrimSpace(*input.MailNickname) == "" || input.Description != nil && *input.Description == "" || input.Classification != nil && *input.Classification == "" {
		return nil, nil, client.ErrRequest
	}
	owner, response, err := s.users.Resolve(ctx, input.Owner, directoryuser.ResolveOptions{AllowCurrent: true, MaxPages: 16})
	if err != nil {
		return nil, response, err
	}
	var alias string
	if input.MailNickname != nil {
		alias = *input.MailNickname
	} else {
		var random [12]byte
		if _, err = rand.Read(random[:]); err != nil {
			return nil, nil, err
		}
		alias = "msteams_" + hex.EncodeToString(random[:])
	}
	result := &ManagedTeam{}
	result.Group, response, err = s.groups.Create(ctx, groupCreation(input, alias, owner.ID))
	if err != nil {
		return result, response, err
	}
	if result.Group == nil || !identifier.UUID(result.Group.ID) {
		return result, response, client.ErrDecode
	}
	result.Team, response, err = s.teams.CreateFromGroup(ctx, result.Group.ID, completeSettings(input.Settings))
	if err == nil && (result.Team == nil || !strings.EqualFold(result.Team.ID, result.Group.ID)) {
		err = client.ErrDecode
	}
	return result, response, err
}

// MigrateGroup reads an existing group and teamifies it once, retaining the group
// on failure. It performs no waiting, deletion or automatic compensation.
func (s *Service) MigrateGroup(ctx context.Context, id string) (*ManagedTeam, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	ctx, stop, err := s.begin(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	defer stop()
	result := &ManagedTeam{}
	var response *resty.Response
	result.Group, response, err = s.groups.GetById(ctx, id, group.ReadOptions{})
	if err != nil {
		return result, response, err
	}
	if result.Group == nil || !strings.EqualFold(result.Group.ID, id) {
		return result, response, client.ErrDecode
	}
	result.Team, response, err = s.teams.CreateFromGroup(ctx, id, completeSettings(team.Settings{}))
	if err == nil && (result.Team == nil || !strings.EqualFold(result.Team.ID, id)) {
		err = client.ErrDecode
	}
	return result, response, err
}
