// Copyright Amazon.com Inc. or its affiliates. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License"). You may
// not use this file except in compliance with the License. A copy of the
// License is located at
//
//     http://aws.amazon.com/apache2.0/
//
// or in the "license" file accompanying this file. This file is distributed
// on an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either
// express or implied. See the License for the specific language governing
// permissions and limitations under the License.

package log_group

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"

	svcapitypes "github.com/aws-controllers-k8s/cloudwatchlogs-controller/apis/v1alpha1"
)

func TestRequeueSyncSubscriptionFiltersHasReason(t *testing.T) {
	if requeueSyncSubscriptionFilters.Error() == "" {
		t.Error("the requeue carries no reason for the log line")
	}
}

func TestNewResourceDelta_SubscriptionFilters(t *testing.T) {
	filter := func(name, pattern string, distribution *string) *svcapitypes.PutSubscriptionFilterInput {
		f := &svcapitypes.PutSubscriptionFilterInput{
			DestinationARN: aws.String("arn:x"),
			FilterPattern:  aws.String(pattern),
			Distribution:   distribution,
		}
		if name != "" {
			f.FilterName = aws.String(name)
		}
		return f
	}
	byLogStream := aws.String("ByLogStream")
	logGroup := func(filters ...*svcapitypes.PutSubscriptionFilterInput) *resource {
		return &resource{ko: &svcapitypes.LogGroup{Spec: svcapitypes.LogGroupSpec{
			Name:                aws.String("lg"),
			SubscriptionFilters: filters,
		}}}
	}

	tests := []struct {
		name     string
		desired  *resource
		latest   *resource
		wantDiff bool
	}{
		{
			name:     "unset distribution matches default",
			desired:  logGroup(filter("f1", "", nil)),
			latest:   logGroup(filter("f1", "", byLogStream)),
			wantDiff: false,
		},
		{
			name:     "reordered filters",
			desired:  logGroup(filter("f1", "", byLogStream), filter("f2", "", byLogStream)),
			latest:   logGroup(filter("f2", "", byLogStream), filter("f1", "", byLogStream)),
			wantDiff: false,
		},
		{
			name:     "changed filter pattern",
			desired:  logGroup(filter("f1", "ERROR", byLogStream)),
			latest:   logGroup(filter("f1", "", byLogStream)),
			wantDiff: true,
		},
		{
			name:     "removed filter",
			desired:  logGroup(),
			latest:   logGroup(filter("f1", "", byLogStream)),
			wantDiff: true,
		},
		{
			name:     "changed distribution",
			desired:  logGroup(filter("f1", "", aws.String("Random"))),
			latest:   logGroup(filter("f1", "", byLogStream)),
			wantDiff: true,
		},
		{
			name:     "desired filter without name",
			desired:  logGroup(filter("", "", nil)),
			latest:   logGroup(filter("f1", "", byLogStream)),
			wantDiff: true,
		},
		{
			name:     "observed distribution nil",
			desired:  logGroup(filter("f1", "", nil)),
			latest:   logGroup(filter("f1", "", nil)),
			wantDiff: false,
		},
		{
			name:     "observed distribution empty",
			desired:  logGroup(filter("f1", "", byLogStream)),
			latest:   logGroup(filter("f1", "", aws.String(""))),
			wantDiff: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			delta := newResourceDelta(tt.desired, tt.latest)
			if got := delta.DifferentAt("Spec.SubscriptionFilters"); got != tt.wantDiff {
				t.Errorf("DifferentAt(Spec.SubscriptionFilters) = %v, want %v", got, tt.wantDiff)
			}
		})
	}
}
