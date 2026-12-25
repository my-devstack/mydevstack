package mcp

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestEC2_Handlers(t *testing.T) {
	reg, port := newEC2TestRegistry(t, false)

	validation := []struct {
		name string
		args string
		want string
	}{
		{"ec2_describe_instances", `{"maxResults":4}`, "maxResults must be between 5 and 1000"},
		{"ec2_describe_instances", `{"maxResults":1001}`, "maxResults must be between 5 and 1000"},
		{"ec2_run_instance", `{}`, "imageId is required"},
		{"ec2_run_instance", `{"imageId":"ami-1"}`, "instanceType is required"},
		{"ec2_run_instance", `{"imageId":"ami-1","instanceType":"t3.micro","minCount":0}`, "minCount and maxCount must be positive"},
		{"ec2_run_instance", `{"imageId":"ami-1","instanceType":"t3.micro","maxCount":0}`, "minCount and maxCount must be positive"},
		{"ec2_describe_instance", `{"instanceIds":[""]}`, "instanceIds[0] is required"},
		{"ec2_describe_instance", `{}`, "instanceId is required"},
		{"ec2_terminate_instance", `{}`, "instanceId is required"},
		{"ec2_start_instance", `{}`, "instanceId is required"},
		{"ec2_stop_instance", `{}`, "instanceId is required"},
		{"ec2_create_key_pair", `{}`, "keyName is required"},
		{"ec2_import_key_pair", `{"keyName":"k"}`, "publicKeyMaterial is required"},
		{"ec2_import_key_pair", `{"keyName":"k","publicKeyMaterial":"!!!"}`, "publicKeyMaterial must be base64"},
		{"ec2_import_key_pair", `{}`, "keyName is required"},
		{"ec2_delete_key_pair", `{}`, "keyName is required"},
		{"ec2_create_security_group", `{}`, "groupName is required"},
		{"ec2_create_security_group", `{"groupName":"g"}`, "description is required"},
		{"ec2_delete_security_group", `{}`, "groupId is required"},
		{"ec2_authorize_security_group_ingress", `{}`, "groupId is required"},
		{"ec2_authorize_security_group_ingress", `{"groupId":"sg-1"}`, "ipProtocol is required"},
	}
	for _, tc := range validation {
		t.Run("invalid_"+tc.name+"_"+tc.want, func(t *testing.T) {
			_, err := callTool(t, reg, tc.name, tc.args)
			require.Error(t, err)
			require.Contains(t, ErrorText(err), tc.want)
			var toolErr *ToolError
			require.ErrorAs(t, err, &toolErr)
			require.Equal(t, KindInvalidArguments, toolErr.Kind)
		})
	}

	t.Run("success handlers", func(t *testing.T) {
		port.EXPECT().DescribeInstances(mock.Anything, mock.MatchedBy(func(in *ec2.DescribeInstancesInput) bool {
			return len(in.InstanceIds) == 1 && len(in.Filters) == 1 && aws.ToInt32(in.MaxResults) == 10 && aws.ToString(in.NextToken) == "tok"
		})).Return(nil, nil).Once()
		_, err := callTool(t, reg, "ec2_describe_instances", `{"instanceIds":["i-1"],"filters":[{"name":"instance-state-name","values":["running"]}],"maxResults":10,"nextToken":"tok"}`)
		require.NoError(t, err)

		port.EXPECT().RunInstances(mock.Anything, mock.MatchedBy(func(in *ec2.RunInstancesInput) bool {
			return aws.ToString(in.ImageId) == "ami-1" && string(in.InstanceType) == "t3.micro" &&
				aws.ToInt32(in.MinCount) == 2 && aws.ToInt32(in.MaxCount) == 3 &&
				aws.ToString(in.KeyName) == "k" && len(in.SecurityGroupIds) == 1 &&
				aws.ToString(in.SubnetId) == "subnet-1" && aws.ToString(in.UserData) == "dXNlcg=="
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "ec2_run_instance", `{"imageId":"ami-1","instanceType":"t3.micro","keyName":"k","securityGroupIds":["sg-1"],"subnetId":"subnet-1","userData":"dXNlcg==","minCount":2,"maxCount":3}`)
		require.NoError(t, err)

		port.EXPECT().RunInstances(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "ec2_run_instance", `{"imageId":"ami-1","instanceType":"t3.micro"}`)
		require.NoError(t, err)

		port.EXPECT().DescribeInstances(mock.Anything, mock.MatchedBy(func(in *ec2.DescribeInstancesInput) bool {
			return len(in.InstanceIds) == 1 && in.InstanceIds[0] == "i-1"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "ec2_describe_instance", `{"instanceId":"i-1"}`)
		require.NoError(t, err)

		port.EXPECT().TerminateInstances(mock.Anything, mock.MatchedBy(func(in *ec2.TerminateInstancesInput) bool {
			return len(in.InstanceIds) == 2
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "ec2_terminate_instance", `{"instanceIds":["i-1","i-2"]}`)
		require.NoError(t, err)

		port.EXPECT().StartInstances(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "ec2_start_instance", `{"instanceId":"i-1"}`)
		require.NoError(t, err)

		port.EXPECT().StopInstances(mock.Anything, mock.MatchedBy(func(in *ec2.StopInstancesInput) bool {
			return len(in.InstanceIds) == 1 && in.Force != nil && *in.Force
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "ec2_stop_instance", `{"instanceId":"i-1","force":true}`)
		require.NoError(t, err)

		port.EXPECT().DescribeKeyPairs(mock.Anything, mock.MatchedBy(func(in *ec2.DescribeKeyPairsInput) bool {
			return len(in.Filters) == 1 && len(in.KeyNames) == 1 && in.KeyNames[0] == "k"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "ec2_describe_key_pairs", `{"filters":[{"name":"key-name","values":["k"]}],"keyNames":["k"]}`)
		require.NoError(t, err)

		port.EXPECT().CreateKeyPair(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "ec2_create_key_pair", `{"keyName":"k"}`)
		require.NoError(t, err)

		port.EXPECT().ImportKeyPair(mock.Anything, mock.MatchedBy(func(in *ec2.ImportKeyPairInput) bool {
			return aws.ToString(in.KeyName) == "k" && string(in.PublicKeyMaterial) == "ssh-rsa AAA"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "ec2_import_key_pair", `{"keyName":"k","publicKeyMaterial":"c3NoLXJzYSBBQUE="}`)
		require.NoError(t, err)

		port.EXPECT().DeleteKeyPair(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "ec2_delete_key_pair", `{"keyName":"k"}`)
		require.NoError(t, err)

		port.EXPECT().DescribeSecurityGroups(mock.Anything, mock.MatchedBy(func(in *ec2.DescribeSecurityGroupsInput) bool {
			return len(in.Filters) == 1 && len(in.GroupIds) == 1 && len(in.GroupNames) == 1 &&
				aws.ToInt32(in.MaxResults) == 10 && aws.ToString(in.NextToken) == "tok"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "ec2_describe_security_groups", `{"filters":[{"name":"vpc-id","values":["vpc-1"]}],"groupIds":["sg-1"],"groupNames":["default"],"maxResults":10,"nextToken":"tok"}`)
		require.NoError(t, err)

		port.EXPECT().CreateSecurityGroup(mock.Anything, mock.MatchedBy(func(in *ec2.CreateSecurityGroupInput) bool {
			return aws.ToString(in.GroupName) == "g" && aws.ToString(in.Description) == "d" && aws.ToString(in.VpcId) == "vpc-1"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "ec2_create_security_group", `{"groupName":"g","description":"d","vpcId":"vpc-1"}`)
		require.NoError(t, err)

		port.EXPECT().DeleteSecurityGroup(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "ec2_delete_security_group", `{"groupId":"sg-1"}`)
		require.NoError(t, err)

		port.EXPECT().AuthorizeSecurityGroupIngress(mock.Anything, mock.MatchedBy(func(in *ec2.AuthorizeSecurityGroupIngressInput) bool {
			return aws.ToString(in.GroupId) == "sg-1" && len(in.IpPermissions) == 1 &&
				len(in.IpPermissions[0].IpRanges) == 1 &&
				aws.ToString(in.IpPermissions[0].IpRanges[0].CidrIp) == "0.0.0.0/0"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "ec2_authorize_security_group_ingress", `{"groupId":"sg-1","ipProtocol":"tcp","fromPort":443,"toPort":443,"cidrIp":"0.0.0.0/0"}`)
		require.NoError(t, err)

		port.EXPECT().AuthorizeSecurityGroupIngress(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "ec2_authorize_security_group_ingress", `{"groupId":"sg-1","ipProtocol":"-1"}`)
		require.NoError(t, err)
	})
}
