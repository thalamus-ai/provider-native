// SPDX-FileCopyrightText: Copyright Contributors to the Thalamus project
// SPDX-License-Identifier: Apache-2.0

package resources

import (
	"net/url"
	"slices"
	"strings"

	corev1 "k8s.io/api/core/v1"
)

const (
	s3Image         = "public.ecr.aws/aws-cli/aws-cli:2.43.2"
	awsAutoEndpoint = "s3.amazonaws.com"
)

// s3Container downloads weights with the AWS CLI.
func s3Container(location, outputDir string) corev1.Container {
	location, rawQuery, _ := strings.Cut(location, "?")
	// Validation guarantees that region is the only query parameter.
	region, _ := strings.CutPrefix(rawQuery, "region=")
	endpoint, path, _ := strings.Cut(location, "/")
	bucket, prefix, _ := strings.Cut(path, "/")
	bucket = unescapeOrRaw(bucket)
	prefix = strings.TrimSuffix(unescapeOrRaw(prefix), "/")

	args := []string{
		"s3", "sync",
		"s3://" + bucket + "/" + prefix,
		outputDir,
		"--no-sign-request",
	}
	if !strings.EqualFold(strings.TrimSuffix(endpoint, "."), awsAutoEndpoint) {
		args = append(args, "--endpoint-url", "https://"+endpoint)
	}
	args = append(args,
		"--region", region,
		"--exclude", "*",
	)
	return corev1.Container{
		Image: s3Image,
		Args:  slices.Concat(args, patternArgs("--include")),
	}
}

func unescapeOrRaw(s string) string {
	if decoded, err := url.PathUnescape(s); err == nil {
		return decoded
	}
	return s
}
