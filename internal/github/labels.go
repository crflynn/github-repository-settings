package github

import (
	"context"
	"fmt"
	"strings"

	gh "github.com/google/go-github/v93/github"

	"github-repository-settings/internal/settings"
)

func (c *Client) applyLabels(ctx context.Context, desired []settings.Label) error {
	if err := settings.ValidateLabels(desired); err != nil {
		return err
	}

	for _, declaration := range desired {
		current, resp, err := c.api.Issues.GetLabel(ctx, c.owner, c.repo, declaration.Name)
		if err != nil && !isNotFound(resp) {
			return fmt.Errorf("get label %q: %w", declaration.Name, err)
		}

		state := declaration.State
		if state == "" {
			state = "present"
		}
		if state == "absent" {
			if isNotFound(resp) {
				continue
			}
			if _, err := c.api.Issues.DeleteLabel(ctx, c.owner, c.repo, declaration.Name); err != nil {
				return fmt.Errorf("delete label %q: %w", declaration.Name, err)
			}
			continue
		}

		if isNotFound(resp) {
			_, _, err := c.api.Issues.CreateLabel(ctx, c.owner, c.repo, gh.CreateIssueLabelRequest{
				Name:        declaration.Name,
				Color:       &declaration.Color,
				Description: declaration.Description,
			})
			if err != nil {
				return fmt.Errorf("create label %q: %w", declaration.Name, err)
			}
			continue
		}

		request := gh.UpdateIssueLabelRequest{}
		if current.Name != declaration.Name {
			request.NewName = &declaration.Name
		}
		if !strings.EqualFold(current.Color, declaration.Color) {
			request.Color = &declaration.Color
		}
		if declaration.Description != nil && (current.Description == nil || *current.Description != *declaration.Description) {
			request.Description = declaration.Description
		}
		if request.NewName != nil || request.Color != nil || request.Description != nil {
			if _, _, err := c.api.Issues.UpdateLabel(ctx, c.owner, c.repo, declaration.Name, request); err != nil {
				return fmt.Errorf("update label %q: %w", declaration.Name, err)
			}
		}
	}
	return nil
}
