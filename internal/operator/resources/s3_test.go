// SPDX-FileCopyrightText: Copyright Contributors to the Thalamus project
// SPDX-License-Identifier: Apache-2.0

package resources

import (
	"slices"
	"testing"
)

func TestS3Container(t *testing.T) {
	got := s3Container("s3.us-west-2.amazonaws.com/air-example-data/rayllm-ossci/qwen3-0.6b?region=us-west-2", "/models/base")
	if got.Image != s3Image {
		t.Errorf("Image:\ngot:  %q\nwant: %q", got.Image, s3Image)
	}
	want := []string{
		"s3", "sync",
		"s3://air-example-data/rayllm-ossci/qwen3-0.6b",
		"/models/base",
		"--no-sign-request",
		"--endpoint-url", "https://s3.us-west-2.amazonaws.com",
		"--region", "us-west-2",
		"--exclude", "*",
		"--include", "*.safetensors",
		"--include", "*.json",
		"--include", "*.txt",
		"--include", "*.model",
		"--include", "*.jinja",
	}
	if !slices.Equal(got.Args, want) {
		t.Errorf("Args:\ngot:  %v\nwant: %v", got.Args, want)
	}
}

func TestS3ContainerAWSAutoEndpoint(t *testing.T) {
	for _, region := range []string{"us-west-2", "cn-north-1", "us-iso-east-1"} {
		t.Run(region, func(t *testing.T) {
			got := s3Container("s3.amazonaws.com/bucket/prefix?region="+region, "/models/base")
			want := []string{
				"s3", "sync",
				"s3://bucket/prefix",
				"/models/base",
				"--no-sign-request",
				"--region", region,
				"--exclude", "*",
				"--include", "*.safetensors",
				"--include", "*.json",
				"--include", "*.txt",
				"--include", "*.model",
				"--include", "*.jinja",
			}
			if !slices.Equal(got.Args, want) {
				t.Errorf("Args:\ngot:  %v\nwant: %v", got.Args, want)
			}
		})
	}
}

func TestS3ContainerCustomEndpoint(t *testing.T) {
	got := s3Container("minio.example.org:9000/models/keys/a%3Fb/?region=auto", "/models/base")
	for _, want := range []string{
		"s3://models/keys/a?b",
		"https://minio.example.org:9000",
		"auto",
	} {
		if !slices.Contains(got.Args, want) {
			t.Errorf("Args missing %q: %v", want, got.Args)
		}
	}
}

func TestS3ContainerRegion(t *testing.T) {
	for _, region := range []string{"us-west-2", "cn-north-1", "us-iso-east-1", "auto", "default"} {
		t.Run(region, func(t *testing.T) {
			got := s3Container("s3.example.com/bucket/prefix?region="+region, "/models/base")
			if !slices.Contains(got.Args, region) {
				t.Errorf("Args missing region %q: %v", region, got.Args)
			}
		})
	}
}
