package httphandlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	apiv1 "github.com/my-devstack/mydevstack/pkg/proxy/internal/api/v1"
)

// serverAdapter implements the generated OpenAPI ServerInterface by delegating
// each operation to the existing ProxyHandler methods. Generated chi wrappers
// bind path/query parameters and pass the original *http.Request through
// untouched, so handlers keep their existing body/query parsing and response
// contracts.
type serverAdapter struct {
	h *ProxyHandler
}

// Compile-time proof the adapter satisfies the generated chi-server interface.
var _ apiv1.ServerInterface = (*serverAdapter)(nil)

// NewServerAdapter returns the generated-interface adapter for handler.
func NewServerAdapter(handler *ProxyHandler) apiv1.ServerInterface {
	return &serverAdapter{h: handler}
}

// RegisterGeneratedRoutes mounts the OpenAPI-generated chi route table on r.
// It is the single source of truth for the proxy HTTP route set.
func (h *ProxyHandler) RegisterGeneratedRoutes(r chi.Router) {
	r.Use(encodeWildcardPathSegments)
	apiv1.HandlerWithOptions(NewServerAdapter(h), apiv1.ChiServerOptions{
		BaseRouter: r,
	})
}

func (a *serverAdapter) AddTags(w http.ResponseWriter, r *http.Request) {
	a.h.addOpenSearchTags(w, r)
}

func (a *serverAdapter) AddTagsToResource(w http.ResponseWriter, r *http.Request) {
	a.h.addTagsToResource(w, r)
}

func (a *serverAdapter) AddUserToGroup(w http.ResponseWriter, r *http.Request, groupName apiv1.GroupNamePath) {
	a.h.addUserToGroup(w, r)
}

func (a *serverAdapter) AdminAddUserToGroup(w http.ResponseWriter, r *http.Request, userPoolId string, username string) {
	a.h.adminAddUserToGroup(w, r)
}

func (a *serverAdapter) AdminCreateUser(w http.ResponseWriter, r *http.Request, userPoolId string) {
	a.h.adminCreateUser(w, r)
}

func (a *serverAdapter) AdminDeleteUser(w http.ResponseWriter, r *http.Request, userPoolId string, username string) {
	a.h.adminDeleteUser(w, r)
}

func (a *serverAdapter) AdminGetUser(w http.ResponseWriter, r *http.Request, userPoolId string, username string) {
	a.h.adminGetUser(w, r)
}

func (a *serverAdapter) AdminInitiateAuth(w http.ResponseWriter, r *http.Request) {
	a.h.adminInitiateAuth(w, r)
}

func (a *serverAdapter) AdminListGroupsForUser(w http.ResponseWriter, r *http.Request, userPoolId string, username string) {
	a.h.adminListGroupsForUser(w, r)
}

func (a *serverAdapter) AdminRemoveUserFromGroup(w http.ResponseWriter, r *http.Request, userPoolId string, username string, groupName string) {
	a.h.adminRemoveUserFromGroup(w, r)
}

func (a *serverAdapter) AdminSetUserPassword(w http.ResponseWriter, r *http.Request, userPoolId string, username string) {
	a.h.adminSetUserPassword(w, r)
}

func (a *serverAdapter) AdminUpdateUserAttributes(w http.ResponseWriter, r *http.Request, userPoolId string, username string) {
	a.h.adminUpdateUserAttributes(w, r)
}

func (a *serverAdapter) AttachRolePolicy(w http.ResponseWriter, r *http.Request, roleName apiv1.RoleNamePath) {
	a.h.attachRolePolicy(w, r)
}

func (a *serverAdapter) AuthorizeSecurityGroupIngress(w http.ResponseWriter, r *http.Request, groupId string) {
	a.h.authorizeIngress(w, r)
}

func (a *serverAdapter) BatchDeleteImage(w http.ResponseWriter, r *http.Request, repositoryName string) {
	a.h.ecrBatchDeleteImage(w, r)
}

func (a *serverAdapter) BatchGetImage(w http.ResponseWriter, r *http.Request, repositoryName string, params apiv1.BatchGetImageParams) {
	a.h.ecrBatchGetImage(w, r)
}

func (a *serverAdapter) BatchGetItem(w http.ResponseWriter, r *http.Request) {
	a.h.batchGetItem(w, r)
}

func (a *serverAdapter) BatchWriteItem(w http.ResponseWriter, r *http.Request) {
	a.h.batchWriteItem(w, r)
}

func (a *serverAdapter) CognitoCreateGroup(w http.ResponseWriter, r *http.Request, userPoolId string) {
	a.h.cognitoCreateGroup(w, r)
}

func (a *serverAdapter) CognitoDeleteGroup(w http.ResponseWriter, r *http.Request, userPoolId string, groupName string) {
	a.h.cognitoDeleteGroup(w, r)
}

func (a *serverAdapter) CognitoGetGroup(w http.ResponseWriter, r *http.Request, userPoolId string, groupName string) {
	a.h.cognitoGetGroup(w, r)
}

func (a *serverAdapter) CognitoListGroups(w http.ResponseWriter, r *http.Request, userPoolId string) {
	a.h.cognitoListGroups(w, r)
}

func (a *serverAdapter) CognitoListTagsForResource(w http.ResponseWriter, r *http.Request, userPoolId string) {
	a.h.cognitoListTagsForResource(w, r)
}

func (a *serverAdapter) CognitoListUsers(w http.ResponseWriter, r *http.Request, userPoolId string) {
	a.h.cognitoListUsers(w, r)
}

func (a *serverAdapter) CognitoListUsersInGroup(w http.ResponseWriter, r *http.Request, userPoolId string, groupName string) {
	a.h.listUsersInGroup(w, r)
}

func (a *serverAdapter) CognitoUpdateTags(w http.ResponseWriter, r *http.Request, userPoolId string) {
	a.h.updateTags(w, r)
}

func (a *serverAdapter) CreateAccessKey(w http.ResponseWriter, r *http.Request) {
	a.h.createAccessKey(w, r)
}

func (a *serverAdapter) CreateApi(w http.ResponseWriter, r *http.Request) {
	a.h.createApi(w, r)
}

func (a *serverAdapter) CreateAuthorizer(w http.ResponseWriter, r *http.Request, apiId string) {
	a.h.createAuthorizerV2(w, r)
}

func (a *serverAdapter) CreateAuthorizerV1(w http.ResponseWriter, r *http.Request, restApiId string) {
	a.h.createAuthorizer(w, r)
}

func (a *serverAdapter) CreateBucket(w http.ResponseWriter, r *http.Request) {
	a.h.createBucket(w, r)
}

func (a *serverAdapter) CreateCacheCluster(w http.ResponseWriter, r *http.Request) {
	a.h.elasticacheOperation(w, r, "CreateCacheCluster")
}

func (a *serverAdapter) CreateCluster(w http.ResponseWriter, r *http.Request) {
	a.h.ecsCreateCluster(w, r)
}

func (a *serverAdapter) CreateClusterV2(w http.ResponseWriter, r *http.Request) {
	a.h.createClusterV2(w, r)
}

func (a *serverAdapter) CreateDBInstance(w http.ResponseWriter, r *http.Request) {
	a.h.rdsOperation(w, r, "CreateDBInstance")
}

func (a *serverAdapter) CreateDeployment(w http.ResponseWriter, r *http.Request, restApiId apiv1.RestApiIdPath) {
	a.h.createDeployment(w, r)
}

func (a *serverAdapter) CreateDistribution(w http.ResponseWriter, r *http.Request) {
	a.h.cloudfrontCreateDistribution(w, r)
}

func (a *serverAdapter) CreateDomain(w http.ResponseWriter, r *http.Request) {
	a.h.createDomain(w, r)
}

func (a *serverAdapter) CreateEmailIdentity(w http.ResponseWriter, r *http.Request) {
	a.h.createEmailIdentity(w, r)
}

func (a *serverAdapter) CreateEmailTemplate(w http.ResponseWriter, r *http.Request) {
	a.h.createEmailTemplate(w, r)
}

func (a *serverAdapter) CreateEventSourceMapping(w http.ResponseWriter, r *http.Request) {
	a.h.createEventSourceMapping(w, r)
}

func (a *serverAdapter) CreateFunction(w http.ResponseWriter, r *http.Request) {
	a.h.createFunction(w, r)
}

func (a *serverAdapter) CreateGroup(w http.ResponseWriter, r *http.Request) {
	a.h.createGroup(w, r)
}

func (a *serverAdapter) CreateIntegration(w http.ResponseWriter, r *http.Request, apiId apiv1.ApiIdPath) {
	a.h.createIntegrationV2(w, r)
}

func (a *serverAdapter) CreateInvalidation(w http.ResponseWriter, r *http.Request, id string) {
	a.h.cloudfrontCreateInvalidation(w, r)
}

func (a *serverAdapter) CreateKey(w http.ResponseWriter, r *http.Request) {
	a.h.createKey(w, r)
}

func (a *serverAdapter) CreateKeyPair(w http.ResponseWriter, r *http.Request) {
	a.h.createKeyPair(w, r)
}

func (a *serverAdapter) CreateLogGroup(w http.ResponseWriter, r *http.Request) {
	a.h.createLogGroup(w, r)
}

func (a *serverAdapter) CreateLogStream(w http.ResponseWriter, r *http.Request, logGroupName apiv1.LogGroupNamePath) {
	a.h.createLogStream(w, r)
}

func (a *serverAdapter) CreateOriginAccessControl(w http.ResponseWriter, r *http.Request) {
	a.h.cloudfrontCreateOriginAccessControl(w, r)
}

func (a *serverAdapter) CreatePolicy(w http.ResponseWriter, r *http.Request) {
	a.h.createPolicy(w, r)
}

func (a *serverAdapter) CreateQueue(w http.ResponseWriter, r *http.Request) {
	a.h.createQueue(w, r)
}

func (a *serverAdapter) CreateReplicationGroup(w http.ResponseWriter, r *http.Request) {
	a.h.elasticacheOperation(w, r, "CreateReplicationGroup")
}

func (a *serverAdapter) CreateRepository(w http.ResponseWriter, r *http.Request) {
	a.h.ecrCreateRepository(w, r)
}

func (a *serverAdapter) CreateResource(w http.ResponseWriter, r *http.Request, restApiId apiv1.RestApiIdPath) {
	a.h.createResource(w, r)
}

func (a *serverAdapter) CreateResourceServer(w http.ResponseWriter, r *http.Request, userPoolId string) {
	a.h.createResourceServer(w, r)
}

func (a *serverAdapter) CreateRestApi(w http.ResponseWriter, r *http.Request) {
	a.h.createRestApi(w, r)
}

func (a *serverAdapter) CreateRole(w http.ResponseWriter, r *http.Request) {
	a.h.createRole(w, r)
}

func (a *serverAdapter) CreateRoute(w http.ResponseWriter, r *http.Request, apiId apiv1.ApiIdPath) {
	a.h.createRoute(w, r)
}

func (a *serverAdapter) CreateSecret(w http.ResponseWriter, r *http.Request) {
	a.h.createSecret(w, r)
}

func (a *serverAdapter) CreateSecurityGroup(w http.ResponseWriter, r *http.Request) {
	a.h.createSecurityGroup(w, r)
}

func (a *serverAdapter) CreateService(w http.ResponseWriter, r *http.Request) {
	a.h.ecsCreateService(w, r)
}

func (a *serverAdapter) CreateStack(w http.ResponseWriter, r *http.Request) {
	a.h.createStack(w, r)
}

func (a *serverAdapter) CreateStage(w http.ResponseWriter, r *http.Request, apiId apiv1.ApiIdPath) {
	a.h.createStageV2(w, r)
}

func (a *serverAdapter) CreateStageV1(w http.ResponseWriter, r *http.Request, restApiId apiv1.RestApiIdPath) {
	a.h.createStage(w, r)
}

func (a *serverAdapter) CreateStateMachine(w http.ResponseWriter, r *http.Request) {
	a.h.createStateMachine(w, r)
}

func (a *serverAdapter) CreateStream(w http.ResponseWriter, r *http.Request) {
	a.h.createStream(w, r)
}

func (a *serverAdapter) CreateTable(w http.ResponseWriter, r *http.Request) {
	a.h.createTable(w, r)
}

func (a *serverAdapter) CreateTopic(w http.ResponseWriter, r *http.Request) {
	a.h.createTopic(w, r)
}

func (a *serverAdapter) CreateUser(w http.ResponseWriter, r *http.Request) {
	a.h.createUser(w, r)
}

func (a *serverAdapter) CreateUserPool(w http.ResponseWriter, r *http.Request) {
	a.h.createUserPool(w, r)
}

func (a *serverAdapter) CreateUserPoolClient(w http.ResponseWriter, r *http.Request, userPoolId string) {
	a.h.createUserPoolClient(w, r)
}

func (a *serverAdapter) Decrypt(w http.ResponseWriter, r *http.Request) {
	a.h.decrypt(w, r)
}

func (a *serverAdapter) DeleteAccessKey(w http.ResponseWriter, r *http.Request, accessKeyId string) {
	a.h.deleteAccessKey(w, r)
}

func (a *serverAdapter) DeleteAlarms(w http.ResponseWriter, r *http.Request, alarmName string) {
	a.h.deleteAlarms(w, r)
}

func (a *serverAdapter) DeleteAlias(w http.ResponseWriter, r *http.Request, aliasName string) {
	a.h.deleteAlias(w, r)
}

func (a *serverAdapter) DeleteApi(w http.ResponseWriter, r *http.Request, apiId apiv1.ApiIdPath) {
	a.h.deleteApi(w, r)
}

func (a *serverAdapter) DeleteAuthorizer(w http.ResponseWriter, r *http.Request, apiId string, authorizerId string) {
	a.h.deleteAuthorizerV2(w, r)
}

func (a *serverAdapter) DeleteAuthorizerV1(w http.ResponseWriter, r *http.Request, restApiId string, authorizerId string) {
	a.h.deleteAuthorizer(w, r)
}

func (a *serverAdapter) DeleteBucket(w http.ResponseWriter, r *http.Request, bucket apiv1.BucketPath, params apiv1.DeleteBucketParams) {
	a.h.deleteBucket(w, r)
}

func (a *serverAdapter) DeleteBucketLifecycleConfiguration(w http.ResponseWriter, r *http.Request, bucket apiv1.BucketPath) {
	a.h.deleteBucketLifecycleConfiguration(w, r)
}

func (a *serverAdapter) DeleteCacheCluster(w http.ResponseWriter, r *http.Request, id string) {
	a.h.elasticacheOperation(w, r, "DeleteCacheCluster")
}

func (a *serverAdapter) DeleteCluster(w http.ResponseWriter, r *http.Request, clusterName string) {
	a.h.ecsDeleteCluster(w, r)
}

func (a *serverAdapter) DeleteDBInstance(w http.ResponseWriter, r *http.Request, id string) {
	a.h.rdsOperation(w, r, "DeleteDBInstance")
}

func (a *serverAdapter) DeleteDeployment(w http.ResponseWriter, r *http.Request, restApiId apiv1.RestApiIdPath, deploymentId string) {
	a.h.deleteDeployment(w, r)
}

func (a *serverAdapter) DeleteDistribution(w http.ResponseWriter, r *http.Request, id string) {
	a.h.cloudfrontDeleteDistribution(w, r)
}

func (a *serverAdapter) DeleteDomain(w http.ResponseWriter, r *http.Request, domainName apiv1.DomainNamePath) {
	a.h.deleteDomain(w, r)
}

func (a *serverAdapter) DeleteEmailIdentity(w http.ResponseWriter, r *http.Request, emailIdentity apiv1.EmailIdentityPath) {
	a.h.deleteEmailIdentity(w, r)
}

func (a *serverAdapter) DeleteEmailTemplate(w http.ResponseWriter, r *http.Request, templateName apiv1.TemplateNamePath) {
	a.h.deleteEmailTemplate(w, r)
}

func (a *serverAdapter) DeleteEventSourceMapping(w http.ResponseWriter, r *http.Request, uuid apiv1.UuidPath) {
	a.h.deleteEventSourceMapping(w, r)
}

func (a *serverAdapter) DeleteFunction(w http.ResponseWriter, r *http.Request, functionName apiv1.FunctionNamePath, params apiv1.DeleteFunctionParams) {
	a.h.deleteFunction(w, r)
}

func (a *serverAdapter) DeleteGroup(w http.ResponseWriter, r *http.Request, groupName apiv1.GroupNamePath) {
	a.h.deleteGroup(w, r)
}

func (a *serverAdapter) DeleteIntegration(w http.ResponseWriter, r *http.Request, apiId apiv1.ApiIdPath, integrationId string) {
	a.h.deleteIntegrationV2(w, r)
}

func (a *serverAdapter) DeleteIntegrationV1(w http.ResponseWriter, r *http.Request, restApiId apiv1.RestApiIdPath, resourceId string, httpMethod string) {
	a.h.deleteIntegration(w, r)
}

func (a *serverAdapter) DeleteItem(w http.ResponseWriter, r *http.Request, tableName apiv1.TableNamePath, key string) {
	a.h.deleteItem(w, r)
}

func (a *serverAdapter) DeleteItemByBody(w http.ResponseWriter, r *http.Request, tableName apiv1.TableNamePath) {
	a.h.deleteItem(w, r)
}

func (a *serverAdapter) DeleteKeyPair(w http.ResponseWriter, r *http.Request, keyName string) {
	a.h.deleteKeyPair(w, r)
}

func (a *serverAdapter) DeleteLogGroup(w http.ResponseWriter, r *http.Request, logGroupName apiv1.LogGroupNamePath) {
	a.h.deleteLogGroup(w, r)
}

func (a *serverAdapter) DeleteMSKCluster(w http.ResponseWriter, r *http.Request, clusterArn apiv1.ClusterArnPath) {
	a.h.deleteCluster(w, r)
}

func (a *serverAdapter) DeleteMessage(w http.ResponseWriter, r *http.Request, queueName apiv1.QueueNamePath, receiptHandle string) {
	a.h.deleteMessage(w, r)
}

func (a *serverAdapter) DeleteMethod(w http.ResponseWriter, r *http.Request, restApiId apiv1.RestApiIdPath, resourceId string, httpMethod string) {
	a.h.deleteMethod(w, r)
}

func (a *serverAdapter) DeleteObject(w http.ResponseWriter, r *http.Request, bucket apiv1.BucketPath, key apiv1.KeyPath, params apiv1.DeleteObjectParams) {
	a.h.deleteObject(w, r)
}

func (a *serverAdapter) DeleteOriginAccessControl(w http.ResponseWriter, r *http.Request, id string) {
	a.h.cloudfrontDeleteOriginAccessControl(w, r)
}

func (a *serverAdapter) DeleteParameter(w http.ResponseWriter, r *http.Request, parameterName apiv1.ParameterNamePath) {
	a.h.deleteParameter(w, r)
}

func (a *serverAdapter) DeletePolicy(w http.ResponseWriter, r *http.Request) {
	a.h.deletePolicy(w, r)
}

func (a *serverAdapter) DeleteQueue(w http.ResponseWriter, r *http.Request, queueName apiv1.QueueNamePath) {
	a.h.deleteQueue(w, r)
}

func (a *serverAdapter) DeleteReplicationGroup(w http.ResponseWriter, r *http.Request, id string) {
	a.h.elasticacheOperation(w, r, "DeleteReplicationGroup")
}

func (a *serverAdapter) DeleteRepository(w http.ResponseWriter, r *http.Request, repositoryName string, params apiv1.DeleteRepositoryParams) {
	a.h.ecrDeleteRepository(w, r)
}

func (a *serverAdapter) DeleteResource(w http.ResponseWriter, r *http.Request, restApiId apiv1.RestApiIdPath, resourceId string) {
	a.h.deleteResource(w, r)
}

func (a *serverAdapter) DeleteResourceServer(w http.ResponseWriter, r *http.Request, userPoolId string, identifier string) {
	a.h.deleteResourceServer(w, r)
}

func (a *serverAdapter) DeleteRestApi(w http.ResponseWriter, r *http.Request, restApiId apiv1.RestApiIdPath) {
	a.h.deleteRestApi(w, r)
}

func (a *serverAdapter) DeleteRole(w http.ResponseWriter, r *http.Request, roleName apiv1.RoleNamePath) {
	a.h.deleteRole(w, r)
}

func (a *serverAdapter) DeleteRoute(w http.ResponseWriter, r *http.Request, apiId apiv1.ApiIdPath, routeId string) {
	a.h.deleteRoute(w, r)
}

func (a *serverAdapter) DeleteSecret(w http.ResponseWriter, r *http.Request, secretId apiv1.SecretIdPath) {
	a.h.deleteSecret(w, r)
}

func (a *serverAdapter) DeleteSecurityGroup(w http.ResponseWriter, r *http.Request, groupId string) {
	a.h.deleteSecurityGroup(w, r)
}

func (a *serverAdapter) DeleteService(w http.ResponseWriter, r *http.Request, service string) {
	a.h.ecsDeleteService(w, r)
}

func (a *serverAdapter) DeleteStack(w http.ResponseWriter, r *http.Request, stackName apiv1.StackNamePath) {
	a.h.deleteStack(w, r)
}

func (a *serverAdapter) DeleteStage(w http.ResponseWriter, r *http.Request, apiId apiv1.ApiIdPath, stageName string) {
	a.h.deleteStageV2(w, r)
}

func (a *serverAdapter) DeleteStageV1(w http.ResponseWriter, r *http.Request, restApiId apiv1.RestApiIdPath, stageName string) {
	a.h.deleteStage(w, r)
}

func (a *serverAdapter) DeleteStateMachine(w http.ResponseWriter, r *http.Request, stateMachineArn apiv1.StateMachineArnPath) {
	a.h.deleteStateMachine(w, r)
}

func (a *serverAdapter) DeleteStream(w http.ResponseWriter, r *http.Request, streamName apiv1.StreamNamePath) {
	a.h.deleteStream(w, r)
}

func (a *serverAdapter) DeleteTable(w http.ResponseWriter, r *http.Request, tableName apiv1.TableNamePath) {
	a.h.deleteTable(w, r)
}

func (a *serverAdapter) DeleteTopic(w http.ResponseWriter, r *http.Request, topicArn apiv1.TopicArnPath) {
	a.h.deleteTopic(w, r)
}

func (a *serverAdapter) DeleteUser(w http.ResponseWriter, r *http.Request, userName apiv1.UserNamePath) {
	a.h.deleteUser(w, r)
}

func (a *serverAdapter) DeleteUserPool(w http.ResponseWriter, r *http.Request, userPoolId string) {
	a.h.deleteUserPool(w, r)
}

func (a *serverAdapter) DeleteUserPoolClient(w http.ResponseWriter, r *http.Request, userPoolId string, clientId string) {
	a.h.deleteUserPoolClient(w, r)
}

func (a *serverAdapter) DeregisterTaskDefinition(w http.ResponseWriter, r *http.Request, taskDefinitionArn string) {
	a.h.ecsDeregisterTaskDefinition(w, r)
}

func (a *serverAdapter) DescribeAlarmHistory(w http.ResponseWriter, r *http.Request, alarmName string) {
	a.h.describeAlarmHistory(w, r)
}

func (a *serverAdapter) DescribeAlarms(w http.ResponseWriter, r *http.Request) {
	a.h.describeAlarms(w, r)
}

func (a *serverAdapter) DescribeCacheClusters(w http.ResponseWriter, r *http.Request) {
	a.h.elasticacheOperation(w, r, "DescribeCacheClusters")
}

func (a *serverAdapter) DescribeCacheParameterGroups(w http.ResponseWriter, r *http.Request) {
	a.h.elasticacheOperation(w, r, "DescribeCacheParameterGroups")
}

func (a *serverAdapter) DescribeCacheParameters(w http.ResponseWriter, r *http.Request) {
	a.h.elasticacheOperation(w, r, "DescribeCacheParameters")
}

func (a *serverAdapter) DescribeCacheSecurityGroups(w http.ResponseWriter, r *http.Request) {
	a.h.elasticacheOperation(w, r, "DescribeCacheSecurityGroups")
}

func (a *serverAdapter) DescribeCacheSubnetGroups(w http.ResponseWriter, r *http.Request) {
	a.h.elasticacheOperation(w, r, "DescribeCacheSubnetGroups")
}

func (a *serverAdapter) DescribeCluster(w http.ResponseWriter, r *http.Request, clusterName string) {
	a.h.ecsDescribeClusters(w, r)
}

func (a *serverAdapter) DescribeClusterV2(w http.ResponseWriter, r *http.Request, clusterArn apiv1.ClusterArnPath) {
	a.h.describeClusterV2(w, r)
}

func (a *serverAdapter) DescribeDBEngineVersions(w http.ResponseWriter, r *http.Request) {
	a.h.rdsOperation(w, r, "DescribeDBEngineVersions")
}

func (a *serverAdapter) DescribeDBInstances(w http.ResponseWriter, r *http.Request) {
	a.h.rdsOperation(w, r, "DescribeDBInstances")
}

func (a *serverAdapter) DescribeDBSubnetGroups(w http.ResponseWriter, r *http.Request) {
	a.h.rdsOperation(w, r, "DescribeDBSubnetGroups")
}

func (a *serverAdapter) DescribeDomain(w http.ResponseWriter, r *http.Request, domainName apiv1.DomainNamePath) {
	a.h.describeDomain(w, r)
}

func (a *serverAdapter) DescribeDomainConfig(w http.ResponseWriter, r *http.Request, domainName apiv1.DomainNamePath) {
	a.h.describeDomainConfig(w, r)
}

func (a *serverAdapter) DescribeExecution(w http.ResponseWriter, r *http.Request, executionArn apiv1.ExecutionArnPath) {
	a.h.describeExecution(w, r)
}

func (a *serverAdapter) DescribeImages(w http.ResponseWriter, r *http.Request, repositoryName string) {
	a.h.ecrDescribeImages(w, r)
}

func (a *serverAdapter) DescribeInstance(w http.ResponseWriter, r *http.Request, instanceId string) {
	a.h.getInstance(w, r)
}

func (a *serverAdapter) DescribeInstances(w http.ResponseWriter, r *http.Request) {
	a.h.listInstances(w, r)
}

func (a *serverAdapter) DescribeKey(w http.ResponseWriter, r *http.Request, keyId apiv1.KeyIdPath) {
	a.h.describeKey(w, r)
}

func (a *serverAdapter) DescribeKeyPairs(w http.ResponseWriter, r *http.Request) {
	a.h.listKeyPairs(w, r)
}

func (a *serverAdapter) DescribeLogGroups(w http.ResponseWriter, r *http.Request) {
	a.h.describeLogGroups(w, r)
}

func (a *serverAdapter) DescribeLogStreams(w http.ResponseWriter, r *http.Request, logGroupName apiv1.LogGroupNamePath) {
	a.h.describeLogStreams(w, r)
}

func (a *serverAdapter) DescribeMetricFilters(w http.ResponseWriter, r *http.Request) {
	a.h.describeMetricFilters(w, r)
}

func (a *serverAdapter) DescribeParametersOrBatchGet(w http.ResponseWriter, r *http.Request, params apiv1.DescribeParametersOrBatchGetParams) {
	a.h.parametersGETDispatcher(w, r)
}

func (a *serverAdapter) DescribeReplicationGroups(w http.ResponseWriter, r *http.Request) {
	a.h.elasticacheOperation(w, r, "DescribeReplicationGroups")
}

func (a *serverAdapter) DescribeRepositories(w http.ResponseWriter, r *http.Request) {
	a.h.ecrDescribeRepositories(w, r)
}

func (a *serverAdapter) DescribeRepository(w http.ResponseWriter, r *http.Request, repositoryName string) {
	a.h.ecrDescribeRepository(w, r)
}

func (a *serverAdapter) DescribeResourceServer(w http.ResponseWriter, r *http.Request, userPoolId string, identifier string) {
	a.h.describeResourceServer(w, r)
}

func (a *serverAdapter) DescribeSecret(w http.ResponseWriter, r *http.Request, secretId apiv1.SecretIdPath) {
	a.h.describeSecret(w, r)
}

func (a *serverAdapter) DescribeSecurityGroups(w http.ResponseWriter, r *http.Request) {
	a.h.listSecurityGroups(w, r)
}

func (a *serverAdapter) DescribeService(w http.ResponseWriter, r *http.Request, service string, params apiv1.DescribeServiceParams) {
	a.h.ecsDescribeServices(w, r)
}

func (a *serverAdapter) DescribeSnapshots(w http.ResponseWriter, r *http.Request) {
	a.h.elasticacheOperation(w, r, "DescribeSnapshots")
}

func (a *serverAdapter) DescribeStacks(w http.ResponseWriter, r *http.Request, stackName apiv1.StackNamePath) {
	a.h.describeStacks(w, r)
}

func (a *serverAdapter) DescribeStateMachine(w http.ResponseWriter, r *http.Request, stateMachineArn apiv1.StateMachineArnPath) {
	a.h.describeStateMachine(w, r)
}

func (a *serverAdapter) DescribeStream(w http.ResponseWriter, r *http.Request, streamName apiv1.StreamNamePath) {
	a.h.describeStream(w, r)
}

func (a *serverAdapter) DescribeStreamSummary(w http.ResponseWriter, r *http.Request, streamName apiv1.StreamNamePath) {
	a.h.describeStreamSummary(w, r)
}

func (a *serverAdapter) DescribeTable(w http.ResponseWriter, r *http.Request, tableName apiv1.TableNamePath) {
	a.h.describeTable(w, r)
}

func (a *serverAdapter) DescribeTask(w http.ResponseWriter, r *http.Request, taskArn string) {
	a.h.ecsDescribeTasks(w, r)
}

func (a *serverAdapter) DescribeTaskDefinition(w http.ResponseWriter, r *http.Request, taskDefinitionArn string) {
	a.h.ecsDescribeTaskDefinition(w, r)
}

func (a *serverAdapter) DescribeTimeToLive(w http.ResponseWriter, r *http.Request, tableName apiv1.TableNamePath) {
	a.h.describeTimeToLive(w, r)
}

func (a *serverAdapter) DescribeUpdateActions(w http.ResponseWriter, r *http.Request) {
	a.h.elasticacheOperation(w, r, "DescribeUpdateActions")
}

func (a *serverAdapter) DescribeUserPool(w http.ResponseWriter, r *http.Request, userPoolId string) {
	a.h.describeUserPool(w, r)
}

func (a *serverAdapter) DescribeUserPoolClient(w http.ResponseWriter, r *http.Request, userPoolId string, clientId string) {
	a.h.describeUserPoolClient(w, r)
}

func (a *serverAdapter) DetachRolePolicy(w http.ResponseWriter, r *http.Request, roleName apiv1.RoleNamePath) {
	a.h.detachRolePolicy(w, r)
}

func (a *serverAdapter) DisableEnhancedMonitoring(w http.ResponseWriter, r *http.Request, streamName apiv1.StreamNamePath) {
	a.h.disableEnhancedMonitoring(w, r)
}

func (a *serverAdapter) DisableKey(w http.ResponseWriter, r *http.Request, keyId apiv1.KeyIdPath) {
	a.h.disableKey(w, r)
}

func (a *serverAdapter) DynamodbStreamsDescribeStream(w http.ResponseWriter, r *http.Request, streamArn apiv1.StreamArnPath) {
	a.h.describeStreamStreams(w, r)
}

func (a *serverAdapter) DynamodbStreamsGetRecords(w http.ResponseWriter, r *http.Request, streamArn apiv1.StreamArnPath, shardId apiv1.ShardIdPath, params apiv1.DynamodbStreamsGetRecordsParams) {
	a.h.getRecordsStreams(w, r)
}

func (a *serverAdapter) DynamodbStreamsGetShardIterator(w http.ResponseWriter, r *http.Request, streamArn apiv1.StreamArnPath, shardId apiv1.ShardIdPath, params apiv1.DynamodbStreamsGetShardIteratorParams) {
	a.h.getShardIteratorStreams(w, r)
}

func (a *serverAdapter) DynamodbStreamsListStreams(w http.ResponseWriter, r *http.Request) {
	a.h.listStreamsStreams(w, r)
}

func (a *serverAdapter) EnableEnhancedMonitoring(w http.ResponseWriter, r *http.Request, streamName apiv1.StreamNamePath) {
	a.h.enableEnhancedMonitoring(w, r)
}

func (a *serverAdapter) EnableKey(w http.ResponseWriter, r *http.Request, keyId apiv1.KeyIdPath) {
	a.h.enableKey(w, r)
}

func (a *serverAdapter) Encrypt(w http.ResponseWriter, r *http.Request) {
	a.h.encrypt(w, r)
}

func (a *serverAdapter) GenerateDataKey(w http.ResponseWriter, r *http.Request) {
	a.h.generateDataKey(w, r)
}

func (a *serverAdapter) GenerateRandom(w http.ResponseWriter, r *http.Request) {
	a.h.generateRandom(w, r)
}

func (a *serverAdapter) GetApi(w http.ResponseWriter, r *http.Request, apiId apiv1.ApiIdPath) {
	a.h.getApi(w, r)
}

func (a *serverAdapter) GetApis(w http.ResponseWriter, r *http.Request) {
	a.h.getApis(w, r)
}

func (a *serverAdapter) GetAuthorizationToken(w http.ResponseWriter, r *http.Request) {
	a.h.ecrGetAuthorizationToken(w, r)
}

func (a *serverAdapter) GetAuthorizer(w http.ResponseWriter, r *http.Request, apiId string, authorizerId string) {
	a.h.getAuthorizerV2(w, r)
}

func (a *serverAdapter) GetAuthorizerV1(w http.ResponseWriter, r *http.Request, restApiId string, authorizerId string) {
	a.h.getAuthorizer(w, r)
}

func (a *serverAdapter) GetBootstrapBrokers(w http.ResponseWriter, r *http.Request, clusterArn apiv1.ClusterArnPath) {
	a.h.getBootstrapBrokers(w, r)
}

func (a *serverAdapter) GetBucketEncryption(w http.ResponseWriter, r *http.Request, bucket apiv1.BucketPath) {
	a.h.getBucketEncryption(w, r)
}

func (a *serverAdapter) GetBucketLifecycleConfiguration(w http.ResponseWriter, r *http.Request, bucket apiv1.BucketPath) {
	a.h.getBucketLifecycleConfiguration(w, r)
}

func (a *serverAdapter) GetBucketNotificationConfiguration(w http.ResponseWriter, r *http.Request, bucket apiv1.BucketPath) {
	a.h.getBucketNotificationConfiguration(w, r)
}

func (a *serverAdapter) GetBucketPolicy(w http.ResponseWriter, r *http.Request, bucket apiv1.BucketPath) {
	a.h.getBucketPolicy(w, r)
}

func (a *serverAdapter) GetBucketTagging(w http.ResponseWriter, r *http.Request, bucket apiv1.BucketPath) {
	a.h.getBucketTagging(w, r)
}

func (a *serverAdapter) GetBucketVersioning(w http.ResponseWriter, r *http.Request, bucket apiv1.BucketPath) {
	a.h.getBucketVersioning(w, r)
}

func (a *serverAdapter) GetCompatibleVersions(w http.ResponseWriter, r *http.Request) {
	a.h.getCompatibleVersions(w, r)
}

func (a *serverAdapter) GetCustomVerificationEmailTemplate(w http.ResponseWriter, r *http.Request, templateName apiv1.TemplateNamePath) {
	a.h.getCustomVerificationEmailTemplate(w, r)
}

func (a *serverAdapter) GetDedicatedIpPool(w http.ResponseWriter, r *http.Request, poolName string) {
	a.h.getDedicatedIpPool(w, r)
}

func (a *serverAdapter) GetDedicatedIpPoolWarmupAttributes(w http.ResponseWriter, r *http.Request, poolName string) {
	a.h.getDedicatedIpWarmupAttributes(w, r)
}

func (a *serverAdapter) GetDeployments(w http.ResponseWriter, r *http.Request, restApiId apiv1.RestApiIdPath) {
	a.h.getDeployments(w, r)
}

func (a *serverAdapter) GetDistribution(w http.ResponseWriter, r *http.Request, id string) {
	a.h.cloudfrontGetDistribution(w, r)
}

func (a *serverAdapter) GetEmailIdentity(w http.ResponseWriter, r *http.Request, emailIdentity apiv1.EmailIdentityPath) {
	a.h.getEmailIdentity(w, r)
}

func (a *serverAdapter) GetEmailTemplate(w http.ResponseWriter, r *http.Request, templateName apiv1.TemplateNamePath) {
	a.h.getEmailTemplate(w, r)
}

func (a *serverAdapter) GetEventSourceMapping(w http.ResponseWriter, r *http.Request, uuid apiv1.UuidPath) {
	a.h.getEventSourceMapping(w, r)
}

func (a *serverAdapter) GetExecutionHistory(w http.ResponseWriter, r *http.Request, executionArn apiv1.ExecutionArnPath) {
	a.h.getExecutionHistory(w, r)
}

func (a *serverAdapter) GetFunction(w http.ResponseWriter, r *http.Request, functionName apiv1.FunctionNamePath, params apiv1.GetFunctionParams) {
	a.h.getFunction(w, r)
}

func (a *serverAdapter) GetFunctionConfiguration(w http.ResponseWriter, r *http.Request, functionName apiv1.FunctionNamePath, params apiv1.GetFunctionConfigurationParams) {
	a.h.getFunctionConfiguration(w, r)
}

func (a *serverAdapter) GetGroup(w http.ResponseWriter, r *http.Request, groupName apiv1.GroupNamePath) {
	a.h.getGroup(w, r)
}

func (a *serverAdapter) GetHealth(w http.ResponseWriter, r *http.Request) {
	a.h.HealthCheck(w, r)
}

func (a *serverAdapter) GetIntegration(w http.ResponseWriter, r *http.Request, restApiId apiv1.RestApiIdPath, resourceId string, httpMethod string) {
	a.h.getIntegration(w, r)
}

func (a *serverAdapter) GetIntegrations(w http.ResponseWriter, r *http.Request, apiId apiv1.ApiIdPath) {
	a.h.getIntegrationsV2(w, r)
}

func (a *serverAdapter) GetInvokeUrlV1GET(w http.ResponseWriter, r *http.Request, restApiId apiv1.RestApiIdPath, params apiv1.GetInvokeUrlV1GETParams) {
	a.h.getInvokeUrlGET(w, r)
}

func (a *serverAdapter) GetInvokeUrlV2GET(w http.ResponseWriter, r *http.Request, apiId apiv1.ApiIdPath, params apiv1.GetInvokeUrlV2GETParams) {
	a.h.getInvokeUrlV2GET(w, r)
}

func (a *serverAdapter) GetItem(w http.ResponseWriter, r *http.Request, tableName apiv1.TableNamePath, key string) {
	a.h.getItem(w, r)
}

func (a *serverAdapter) GetKeyPolicy(w http.ResponseWriter, r *http.Request, keyId apiv1.KeyIdPath, params apiv1.GetKeyPolicyParams) {
	a.h.getKeyPolicy(w, r)
}

func (a *serverAdapter) GetLogEvents(w http.ResponseWriter, r *http.Request, logGroupName apiv1.LogGroupNamePath, logStreamName apiv1.LogStreamNamePath) {
	a.h.getLogEvents(w, r)
}

func (a *serverAdapter) GetMethod(w http.ResponseWriter, r *http.Request, restApiId apiv1.RestApiIdPath, resourceId string, httpMethod string) {
	a.h.getMethod(w, r)
}

func (a *serverAdapter) GetMetricData(w http.ResponseWriter, r *http.Request, params apiv1.GetMetricDataParams) {
	a.h.getMetricData(w, r)
}

func (a *serverAdapter) GetMetricDataLegacy(w http.ResponseWriter, r *http.Request) {
	a.h.getMetricData(w, r)
}

func (a *serverAdapter) GetMetricStatistics(w http.ResponseWriter, r *http.Request, params apiv1.GetMetricStatisticsParams) {
	a.h.getMetricStatistics(w, r)
}

func (a *serverAdapter) GetObject(w http.ResponseWriter, r *http.Request, bucket apiv1.BucketPath, key apiv1.KeyPath) {
	a.h.getObject(w, r)
}

func (a *serverAdapter) GetParameter(w http.ResponseWriter, r *http.Request, parameterName apiv1.ParameterNamePath) {
	a.h.getParameter(w, r)
}

func (a *serverAdapter) GetParameterHistory(w http.ResponseWriter, r *http.Request, parameterName apiv1.ParameterNamePath, params apiv1.GetParameterHistoryParams) {
	a.h.getParameterHistory(w, r)
}

func (a *serverAdapter) GetParametersByPath(w http.ResponseWriter, r *http.Request, path string, params apiv1.GetParametersByPathParams) {
	a.h.getParametersByPath(w, r)
}

func (a *serverAdapter) GetPublicAccessBlock(w http.ResponseWriter, r *http.Request, bucket apiv1.BucketPath) {
	a.h.getPublicAccessBlock(w, r)
}

func (a *serverAdapter) GetQueueAttributes(w http.ResponseWriter, r *http.Request, queueName apiv1.QueueNamePath, params apiv1.GetQueueAttributesParams) {
	a.h.getQueueAttributes(w, r)
}

func (a *serverAdapter) GetQueueUrl(w http.ResponseWriter, r *http.Request, queueName apiv1.QueueNamePath) {
	a.h.getQueueUrl(w, r)
}

func (a *serverAdapter) GetRandomPasswordGET(w http.ResponseWriter, r *http.Request, params apiv1.GetRandomPasswordGETParams) {
	a.h.getRandomPasswordGET(w, r)
}

func (a *serverAdapter) GetRecords(w http.ResponseWriter, r *http.Request, streamName apiv1.StreamNamePath, shardId apiv1.ShardIdPath) {
	a.h.getRecords(w, r)
}

func (a *serverAdapter) GetResource(w http.ResponseWriter, r *http.Request, restApiId apiv1.RestApiIdPath, resourceId string) {
	a.h.getResource(w, r)
}

func (a *serverAdapter) GetResources(w http.ResponseWriter, r *http.Request, restApiId apiv1.RestApiIdPath) {
	a.h.getResources(w, r)
}

func (a *serverAdapter) GetRestApi(w http.ResponseWriter, r *http.Request, restApiId apiv1.RestApiIdPath) {
	a.h.getRestApi(w, r)
}

func (a *serverAdapter) GetRestApis(w http.ResponseWriter, r *http.Request) {
	a.h.getRestApis(w, r)
}

func (a *serverAdapter) GetRole(w http.ResponseWriter, r *http.Request, roleName apiv1.RoleNamePath) {
	a.h.getRole(w, r)
}

func (a *serverAdapter) GetRolePolicy(w http.ResponseWriter, r *http.Request, roleName apiv1.RoleNamePath, policyName string) {
	a.h.getRolePolicy(w, r)
}

func (a *serverAdapter) GetRoute(w http.ResponseWriter, r *http.Request, apiId apiv1.ApiIdPath, routeId string) {
	a.h.getRoute(w, r)
}

func (a *serverAdapter) GetRoutes(w http.ResponseWriter, r *http.Request, apiId apiv1.ApiIdPath) {
	a.h.getRoutes(w, r)
}

func (a *serverAdapter) GetSecretValue(w http.ResponseWriter, r *http.Request, secretId apiv1.SecretIdPath, params apiv1.GetSecretValueParams) {
	a.h.getSecretValue(w, r)
}

func (a *serverAdapter) GetShardIterator(w http.ResponseWriter, r *http.Request, streamName apiv1.StreamNamePath, shardId apiv1.ShardIdPath, params apiv1.GetShardIteratorParams) {
	a.h.getShardIterator(w, r)
}

func (a *serverAdapter) GetStage(w http.ResponseWriter, r *http.Request, apiId apiv1.ApiIdPath, stageName string) {
	a.h.getStageV2(w, r)
}

func (a *serverAdapter) GetStages(w http.ResponseWriter, r *http.Request, apiId apiv1.ApiIdPath) {
	a.h.getStagesV2(w, r)
}

func (a *serverAdapter) GetStagesV1(w http.ResponseWriter, r *http.Request, restApiId apiv1.RestApiIdPath) {
	a.h.getStages(w, r)
}

func (a *serverAdapter) GetTemplate(w http.ResponseWriter, r *http.Request, stackName apiv1.StackNamePath) {
	a.h.getTemplate(w, r)
}

func (a *serverAdapter) GetUser(w http.ResponseWriter, r *http.Request, userName apiv1.UserNamePath) {
	a.h.getUser(w, r)
}

func (a *serverAdapter) HeadBucket(w http.ResponseWriter, r *http.Request, bucket apiv1.BucketPath) {
	a.h.headBucket(w, r)
}

func (a *serverAdapter) HeadObject(w http.ResponseWriter, r *http.Request, bucket apiv1.BucketPath, key apiv1.KeyPath, params apiv1.HeadObjectParams) {
	a.h.headObject(w, r)
}

func (a *serverAdapter) ImportKeyPair(w http.ResponseWriter, r *http.Request) {
	a.h.importKeyPair(w, r)
}

func (a *serverAdapter) ImportRestApi(w http.ResponseWriter, r *http.Request, restApiId apiv1.RestApiIdPath) {
	a.h.importRestApi(w, r)
}

func (a *serverAdapter) InitiateAuth(w http.ResponseWriter, r *http.Request) {
	a.h.initiateAuth(w, r)
}

func (a *serverAdapter) InvokeFunction(w http.ResponseWriter, r *http.Request, functionName apiv1.FunctionNamePath) {
	a.h.invokeFunction(w, r)
}

func (a *serverAdapter) ListAccessKeys(w http.ResponseWriter, r *http.Request) {
	a.h.listAccessKeys(w, r)
}

func (a *serverAdapter) ListAttachedRolePolicies(w http.ResponseWriter, r *http.Request, roleName apiv1.RoleNamePath) {
	a.h.listAttachedRolePolicies(w, r)
}

func (a *serverAdapter) ListAuthorizers(w http.ResponseWriter, r *http.Request, apiId string) {
	a.h.getAuthorizersV2(w, r)
}

func (a *serverAdapter) ListAuthorizersV1(w http.ResponseWriter, r *http.Request, restApiId string) {
	a.h.getAuthorizers(w, r)
}

func (a *serverAdapter) ListBuckets(w http.ResponseWriter, r *http.Request, params apiv1.ListBucketsParams) {
	a.h.listBuckets(w, r)
}

func (a *serverAdapter) ListClusters(w http.ResponseWriter, r *http.Request, params apiv1.ListClustersParams) {
	a.h.ecsListClusters(w, r)
}

func (a *serverAdapter) ListClustersV2(w http.ResponseWriter, r *http.Request) {
	a.h.listClustersV2(w, r)
}

func (a *serverAdapter) ListCustomVerificationEmailTemplates(w http.ResponseWriter, r *http.Request) {
	a.h.listCustomVerificationEmailTemplates(w, r)
}

func (a *serverAdapter) ListDedicatedIpPools(w http.ResponseWriter, r *http.Request) {
	a.h.listDedicatedIpPools(w, r)
}

func (a *serverAdapter) ListDistributions(w http.ResponseWriter, r *http.Request) {
	a.h.cloudfrontListDistributions(w, r)
}

func (a *serverAdapter) ListDomainNames(w http.ResponseWriter, r *http.Request) {
	a.h.listDomainNames(w, r)
}

func (a *serverAdapter) ListEmailIdentities(w http.ResponseWriter, r *http.Request) {
	a.h.listEmailIdentities(w, r)
}

func (a *serverAdapter) ListEmailTemplates(w http.ResponseWriter, r *http.Request) {
	a.h.listEmailTemplates(w, r)
}

func (a *serverAdapter) ListEventSourceMappings(w http.ResponseWriter, r *http.Request, params apiv1.ListEventSourceMappingsParams) {
	a.h.listEventSourceMappings(w, r)
}

func (a *serverAdapter) ListExecutions(w http.ResponseWriter, r *http.Request, stateMachineArn apiv1.StateMachineArnPath) {
	a.h.listExecutions(w, r)
}

func (a *serverAdapter) ListFunctions(w http.ResponseWriter, r *http.Request, params apiv1.ListFunctionsParams) {
	a.h.listFunctions(w, r)
}

func (a *serverAdapter) ListGroups(w http.ResponseWriter, r *http.Request) {
	a.h.listGroups(w, r)
}

func (a *serverAdapter) ListGroupsForUser(w http.ResponseWriter, r *http.Request, userName apiv1.UserNamePath) {
	a.h.listGroupsForUser(w, r)
}

func (a *serverAdapter) ListImages(w http.ResponseWriter, r *http.Request, repositoryName string) {
	a.h.ecrListImages(w, r)
}

func (a *serverAdapter) ListInvalidations(w http.ResponseWriter, r *http.Request, id string) {
	a.h.cloudfrontListInvalidations(w, r)
}

func (a *serverAdapter) ListKeys(w http.ResponseWriter, r *http.Request) {
	a.h.listKeys(w, r)
}

func (a *serverAdapter) ListMetrics(w http.ResponseWriter, r *http.Request) {
	a.h.listMetrics(w, r)
}

func (a *serverAdapter) ListObjectsV2(w http.ResponseWriter, r *http.Request, bucket apiv1.BucketPath, params apiv1.ListObjectsV2Params) {
	a.h.listObjectsV2(w, r)
}

func (a *serverAdapter) ListObjectVersions(w http.ResponseWriter, r *http.Request, bucket apiv1.BucketPath, params apiv1.ListObjectVersionsParams) {
	a.h.listObjectVersions(w, r)
}

func (a *serverAdapter) ListOriginAccessControls(w http.ResponseWriter, r *http.Request) {
	a.h.cloudfrontListOriginAccessControls(w, r)
}

func (a *serverAdapter) ListPoliciesOrGetByArn(w http.ResponseWriter, r *http.Request, params apiv1.ListPoliciesOrGetByArnParams) {
	a.h.policiesGETDispatcher(w, r)
}

func (a *serverAdapter) ListQueues(w http.ResponseWriter, r *http.Request) {
	a.h.listQueues(w, r)
}

func (a *serverAdapter) ListResourceServers(w http.ResponseWriter, r *http.Request, userPoolId string) {
	a.h.listResourceServers(w, r)
}

func (a *serverAdapter) ListRolePolicies(w http.ResponseWriter, r *http.Request, roleName apiv1.RoleNamePath) {
	a.h.listRolePolicies(w, r)
}

func (a *serverAdapter) ListRoles(w http.ResponseWriter, r *http.Request) {
	a.h.listRoles(w, r)
}

func (a *serverAdapter) ListSecrets(w http.ResponseWriter, r *http.Request) {
	a.h.listSecrets(w, r)
}

func (a *serverAdapter) ListServices(w http.ResponseWriter, r *http.Request, params apiv1.ListServicesParams) {
	a.h.ecsListServices(w, r)
}

func (a *serverAdapter) ListShards(w http.ResponseWriter, r *http.Request, streamName apiv1.StreamNamePath) {
	a.h.listShards(w, r)
}

func (a *serverAdapter) ListStackResources(w http.ResponseWriter, r *http.Request, stackName apiv1.StackNamePath) {
	a.h.listStackResources(w, r)
}

func (a *serverAdapter) ListStacks(w http.ResponseWriter, r *http.Request) {
	a.h.listStacks(w, r)
}

func (a *serverAdapter) ListStateMachines(w http.ResponseWriter, r *http.Request) {
	a.h.listStateMachines(w, r)
}

func (a *serverAdapter) ListStreams(w http.ResponseWriter, r *http.Request) {
	a.h.listStreams(w, r)
}

func (a *serverAdapter) ListSubscriptions(w http.ResponseWriter, r *http.Request) {
	a.h.listSubscriptions(w, r)
}

func (a *serverAdapter) ListSubscriptionsByTopic(w http.ResponseWriter, r *http.Request, topicArn apiv1.TopicArnPath) {
	a.h.listSubscriptionsByTopic(w, r)
}

func (a *serverAdapter) ListSuppressedDestinations(w http.ResponseWriter, r *http.Request) {
	a.h.listSuppressedDestinations(w, r)
}

func (a *serverAdapter) ListTables(w http.ResponseWriter, r *http.Request) {
	a.h.listTables(w, r)
}

func (a *serverAdapter) ListTags(w http.ResponseWriter, r *http.Request) {
	a.h.listOpenSearchTags(w, r)
}

func (a *serverAdapter) ListTagsForResource(w http.ResponseWriter, r *http.Request, repositoryName string) {
	a.h.ecrListTagsForResource(w, r)
}

func (a *serverAdapter) ListTagsForResourceGET(w http.ResponseWriter, r *http.Request, params apiv1.ListTagsForResourceGETParams) {
	a.h.listTagsForResourceGET(w, r)
}

func (a *serverAdapter) ListTaskDefinitionFamilies(w http.ResponseWriter, r *http.Request, params apiv1.ListTaskDefinitionFamiliesParams) {
	a.h.ecsListTaskDefinitionFamilies(w, r)
}

func (a *serverAdapter) ListTaskDefinitions(w http.ResponseWriter, r *http.Request, params apiv1.ListTaskDefinitionsParams) {
	a.h.ecsListTaskDefinitions(w, r)
}

func (a *serverAdapter) ListTasks(w http.ResponseWriter, r *http.Request, params apiv1.ListTasksParams) {
	a.h.ecsListTasks(w, r)
}

func (a *serverAdapter) ListTopics(w http.ResponseWriter, r *http.Request) {
	a.h.listTopics(w, r)
}

func (a *serverAdapter) ListUserPolicies(w http.ResponseWriter, r *http.Request, userName apiv1.UserNamePath) {
	a.h.listUserPolicies(w, r)
}

func (a *serverAdapter) ListUserPoolClients(w http.ResponseWriter, r *http.Request, userPoolId string) {
	a.h.listUserPoolClients(w, r)
}

func (a *serverAdapter) ListUserPools(w http.ResponseWriter, r *http.Request) {
	a.h.listUserPools(w, r)
}

func (a *serverAdapter) ListUsers(w http.ResponseWriter, r *http.Request) {
	a.h.listUsers(w, r)
}

func (a *serverAdapter) ListUsersForGroup(w http.ResponseWriter, r *http.Request, groupName apiv1.GroupNamePath) {
	a.h.listUsersForGroup(w, r)
}

func (a *serverAdapter) MergeShards(w http.ResponseWriter, r *http.Request, streamName apiv1.StreamNamePath, shardId apiv1.ShardIdPath) {
	a.h.mergeShards(w, r)
}

func (a *serverAdapter) ModifyDBInstance(w http.ResponseWriter, r *http.Request, id string) {
	a.h.rdsOperation(w, r, "ModifyDBInstance")
}

func (a *serverAdapter) PresignGetObject(w http.ResponseWriter, r *http.Request, bucket apiv1.BucketPath) {
	a.h.presignGetObject(w, r)
}

func (a *serverAdapter) PresignPutObject(w http.ResponseWriter, r *http.Request, bucket apiv1.BucketPath) {
	a.h.presignPutObject(w, r)
}

func (a *serverAdapter) Publish(w http.ResponseWriter, r *http.Request) {
	a.h.publish(w, r)
}

func (a *serverAdapter) PurgeQueue(w http.ResponseWriter, r *http.Request, queueName apiv1.QueueNamePath) {
	a.h.purgeQueue(w, r)
}

func (a *serverAdapter) PutBucketEncryption(w http.ResponseWriter, r *http.Request, bucket apiv1.BucketPath) {
	a.h.putBucketEncryption(w, r)
}

func (a *serverAdapter) PutBucketLifecycleConfiguration(w http.ResponseWriter, r *http.Request, bucket apiv1.BucketPath) {
	a.h.putBucketLifecycleConfiguration(w, r)
}

func (a *serverAdapter) PutBucketNotificationConfiguration(w http.ResponseWriter, r *http.Request, bucket apiv1.BucketPath) {
	a.h.putBucketNotificationConfiguration(w, r)
}

func (a *serverAdapter) PutBucketPolicy(w http.ResponseWriter, r *http.Request, bucket apiv1.BucketPath) {
	a.h.putBucketPolicy(w, r)
}

func (a *serverAdapter) PutBucketTagging(w http.ResponseWriter, r *http.Request, bucket apiv1.BucketPath) {
	a.h.putBucketTagging(w, r)
}

func (a *serverAdapter) PutBucketVersioning(w http.ResponseWriter, r *http.Request, bucket apiv1.BucketPath) {
	a.h.putBucketVersioning(w, r)
}

func (a *serverAdapter) PutIntegration(w http.ResponseWriter, r *http.Request, restApiId apiv1.RestApiIdPath, resourceId string, httpMethod string) {
	a.h.putIntegration(w, r)
}

func (a *serverAdapter) PutItem(w http.ResponseWriter, r *http.Request, tableName apiv1.TableNamePath) {
	a.h.putItem(w, r)
}

func (a *serverAdapter) PutLogEvents(w http.ResponseWriter, r *http.Request, logGroupName apiv1.LogGroupNamePath, logStreamName apiv1.LogStreamNamePath) {
	a.h.putLogEvents(w, r)
}

func (a *serverAdapter) PutMethod(w http.ResponseWriter, r *http.Request, restApiId apiv1.RestApiIdPath, resourceId string, httpMethod string) {
	a.h.putMethod(w, r)
}

func (a *serverAdapter) PutMetricAlarm(w http.ResponseWriter, r *http.Request) {
	a.h.putMetricAlarm(w, r)
}

func (a *serverAdapter) PutMetricData(w http.ResponseWriter, r *http.Request) {
	a.h.putMetricData(w, r)
}

func (a *serverAdapter) PutMetricFilter(w http.ResponseWriter, r *http.Request) {
	a.h.putMetricFilter(w, r)
}

func (a *serverAdapter) PutObject(w http.ResponseWriter, r *http.Request, bucket apiv1.BucketPath) {
	a.h.putObject(w, r)
}

func (a *serverAdapter) PutParameter(w http.ResponseWriter, r *http.Request) {
	a.h.putParameter(w, r)
}

func (a *serverAdapter) PutPublicAccessBlock(w http.ResponseWriter, r *http.Request, bucket apiv1.BucketPath) {
	a.h.putPublicAccessBlock(w, r)
}

func (a *serverAdapter) PutRecord(w http.ResponseWriter, r *http.Request, streamName apiv1.StreamNamePath) {
	a.h.putRecord(w, r)
}

func (a *serverAdapter) PutRecords(w http.ResponseWriter, r *http.Request, streamName apiv1.StreamNamePath) {
	a.h.putRecords(w, r)
}

func (a *serverAdapter) PutRetentionPolicy(w http.ResponseWriter, r *http.Request, logGroupName apiv1.LogGroupNamePath) {
	a.h.putRetentionPolicy(w, r)
}

func (a *serverAdapter) PutSecretValue(w http.ResponseWriter, r *http.Request, secretId apiv1.SecretIdPath) {
	a.h.putSecretValue(w, r)
}

func (a *serverAdapter) QueryTable(w http.ResponseWriter, r *http.Request, tableName apiv1.TableNamePath) {
	a.h.query(w, r)
}

func (a *serverAdapter) RebootDBInstance(w http.ResponseWriter, r *http.Request, id string) {
	a.h.rdsOperation(w, r, "RebootDBInstance")
}

func (a *serverAdapter) ReceiveMessage(w http.ResponseWriter, r *http.Request, queueName apiv1.QueueNamePath, params apiv1.ReceiveMessageParams) {
	a.h.receiveMessage(w, r)
}

func (a *serverAdapter) RegisterTaskDefinition(w http.ResponseWriter, r *http.Request) {
	a.h.ecsRegisterTaskDefinition(w, r)
}

func (a *serverAdapter) RemoveTags(w http.ResponseWriter, r *http.Request) {
	a.h.removeOpenSearchTags(w, r)
}

func (a *serverAdapter) RemoveTagsFromResource(w http.ResponseWriter, r *http.Request) {
	a.h.removeTagsFromResource(w, r)
}

func (a *serverAdapter) RemoveUserFromGroup(w http.ResponseWriter, r *http.Request, groupName apiv1.GroupNamePath, userName apiv1.UserNamePath) {
	a.h.removeUserFromGroup(w, r)
}

func (a *serverAdapter) RespondToAuthChallenge(w http.ResponseWriter, r *http.Request) {
	a.h.respondToAuthChallenge(w, r)
}

func (a *serverAdapter) RestoreSecret(w http.ResponseWriter, r *http.Request, secretId apiv1.SecretIdPath) {
	a.h.restoreSecret(w, r)
}

func (a *serverAdapter) RotateSecret(w http.ResponseWriter, r *http.Request, secretId apiv1.SecretIdPath) {
	a.h.rotateSecret(w, r)
}

func (a *serverAdapter) RunInstance(w http.ResponseWriter, r *http.Request) {
	a.h.runInstance(w, r)
}

func (a *serverAdapter) RunTask(w http.ResponseWriter, r *http.Request) {
	a.h.ecsRunTask(w, r)
}

func (a *serverAdapter) ScanTable(w http.ResponseWriter, r *http.Request, tableName apiv1.TableNamePath) {
	a.h.scan(w, r)
}

func (a *serverAdapter) ScheduleKeyDeletion(w http.ResponseWriter, r *http.Request, keyId apiv1.KeyIdPath) {
	a.h.scheduleKeyDeletion(w, r)
}

func (a *serverAdapter) SendBulkEmail(w http.ResponseWriter, r *http.Request) {
	a.h.sendBulkEmail(w, r)
}

func (a *serverAdapter) SendEmail(w http.ResponseWriter, r *http.Request) {
	a.h.sendEmail(w, r)
}

func (a *serverAdapter) SendMessage(w http.ResponseWriter, r *http.Request, queueName apiv1.QueueNamePath) {
	a.h.sendMessage(w, r)
}

func (a *serverAdapter) SetAlarmState(w http.ResponseWriter, r *http.Request, alarmName string) {
	a.h.setAlarmState(w, r)
}

func (a *serverAdapter) SetQueueAttributes(w http.ResponseWriter, r *http.Request, queueName apiv1.QueueNamePath) {
	a.h.setQueueAttributes(w, r)
}

func (a *serverAdapter) SplitShard(w http.ResponseWriter, r *http.Request, streamName apiv1.StreamNamePath, shardId apiv1.ShardIdPath) {
	a.h.splitShard(w, r)
}

func (a *serverAdapter) StartExecution(w http.ResponseWriter, r *http.Request, stateMachineArn apiv1.StateMachineArnPath) {
	a.h.startExecution(w, r)
}

func (a *serverAdapter) StartInstance(w http.ResponseWriter, r *http.Request, instanceId string) {
	a.h.startInstance(w, r)
}

func (a *serverAdapter) StopExecution(w http.ResponseWriter, r *http.Request, executionArn apiv1.ExecutionArnPath) {
	a.h.stopExecution(w, r)
}

func (a *serverAdapter) StopInstance(w http.ResponseWriter, r *http.Request, instanceId string) {
	a.h.stopInstance(w, r)
}

func (a *serverAdapter) StopTask(w http.ResponseWriter, r *http.Request) {
	a.h.ecsStopTask(w, r)
}

func (a *serverAdapter) Subscribe(w http.ResponseWriter, r *http.Request) {
	a.h.subscribe(w, r)
}

func (a *serverAdapter) TerminateInstance(w http.ResponseWriter, r *http.Request, instanceId string) {
	a.h.terminateInstance(w, r)
}

func (a *serverAdapter) Unsubscribe(w http.ResponseWriter, r *http.Request, subscriptionArn string) {
	a.h.unsubscribe(w, r)
}

func (a *serverAdapter) UpdateAccessKeyStatus(w http.ResponseWriter, r *http.Request, accessKeyId string) {
	a.h.updateAccessKeyStatus(w, r)
}

func (a *serverAdapter) UpdateAuthorizer(w http.ResponseWriter, r *http.Request, apiId string, authorizerId string) {
	a.h.updateAuthorizerV2(w, r)
}

func (a *serverAdapter) UpdateAuthorizerV1(w http.ResponseWriter, r *http.Request, restApiId string, authorizerId string) {
	a.h.updateAuthorizer(w, r)
}

func (a *serverAdapter) UpdateDistribution(w http.ResponseWriter, r *http.Request, id string) {
	a.h.cloudfrontUpdateDistribution(w, r)
}

func (a *serverAdapter) UpdateDomainConfig(w http.ResponseWriter, r *http.Request, domainName apiv1.DomainNamePath) {
	a.h.updateDomainConfig(w, r)
}

func (a *serverAdapter) UpdateEmailTemplate(w http.ResponseWriter, r *http.Request, templateName apiv1.TemplateNamePath) {
	a.h.updateEmailTemplate(w, r)
}

func (a *serverAdapter) UpdateFunctionCode(w http.ResponseWriter, r *http.Request, functionName apiv1.FunctionNamePath) {
	a.h.updateFunctionCode(w, r)
}

func (a *serverAdapter) UpdateFunctionConfiguration(w http.ResponseWriter, r *http.Request, functionName apiv1.FunctionNamePath) {
	a.h.updateFunctionConfiguration(w, r)
}

func (a *serverAdapter) UpdateGroup(w http.ResponseWriter, r *http.Request, userPoolId string, groupName string) {
	a.h.cognitoUpdateGroup(w, r)
}

func (a *serverAdapter) UpdateIntegration(w http.ResponseWriter, r *http.Request, apiId apiv1.ApiIdPath, integrationId string) {
	a.h.updateIntegrationV2(w, r)
}

func (a *serverAdapter) UpdateItem(w http.ResponseWriter, r *http.Request, tableName apiv1.TableNamePath, key string) {
	a.h.updateItem(w, r)
}

func (a *serverAdapter) UpdateRegion(w http.ResponseWriter, r *http.Request) {
	a.h.SetRegion(w, r)
}

func (a *serverAdapter) UpdateRestApi(w http.ResponseWriter, r *http.Request, restApiId apiv1.RestApiIdPath) {
	a.h.updateRestApi(w, r)
}

func (a *serverAdapter) UpdateRoute(w http.ResponseWriter, r *http.Request, apiId apiv1.ApiIdPath, routeId string) {
	a.h.updateRoute(w, r)
}

func (a *serverAdapter) UpdateSecret(w http.ResponseWriter, r *http.Request, secretId apiv1.SecretIdPath) {
	a.h.updateSecret(w, r)
}

func (a *serverAdapter) UpdateShardCount(w http.ResponseWriter, r *http.Request, streamName apiv1.StreamNamePath) {
	a.h.updateShardCount(w, r)
}

func (a *serverAdapter) UpdateStage(w http.ResponseWriter, r *http.Request, apiId apiv1.ApiIdPath, stageName string) {
	a.h.updateStageV2(w, r)
}

func (a *serverAdapter) UpdateStageV1(w http.ResponseWriter, r *http.Request, restApiId apiv1.RestApiIdPath, stageName string) {
	a.h.updateStage(w, r)
}

func (a *serverAdapter) UpdateStateMachine(w http.ResponseWriter, r *http.Request, stateMachineArn apiv1.StateMachineArnPath) {
	a.h.updateStateMachine(w, r)
}

func (a *serverAdapter) UpdateTable(w http.ResponseWriter, r *http.Request, tableName apiv1.TableNamePath) {
	a.h.updateTable(w, r)
}

func (a *serverAdapter) UpdateTags(w http.ResponseWriter, r *http.Request, repositoryName string) {
	a.h.ecrUpdateTags(w, r)
}

func (a *serverAdapter) UpdateTimeToLive(w http.ResponseWriter, r *http.Request, tableName apiv1.TableNamePath) {
	a.h.updateTimeToLive(w, r)
}

func (a *serverAdapter) UpdateUserPool(w http.ResponseWriter, r *http.Request, userPoolId string) {
	a.h.updateUserPool(w, r)
}

func (a *serverAdapter) UpdateUserPoolClient(w http.ResponseWriter, r *http.Request, userPoolId string, clientId string) {
	a.h.updateUserPoolClient(w, r)
}

func (a *serverAdapter) VpcAllocateElasticIp(w http.ResponseWriter, r *http.Request) {
	a.h.allocateElasticIp(w, r)
}

func (a *serverAdapter) VpcAssociateRouteTable(w http.ResponseWriter, r *http.Request, rtbId string) {
	a.h.associateRouteTable(w, r)
}

func (a *serverAdapter) VpcAttachInternetGateway(w http.ResponseWriter, r *http.Request, igwId string) {
	a.h.attachInternetGateway(w, r)
}

func (a *serverAdapter) VpcCreateFlowLogs(w http.ResponseWriter, r *http.Request) {
	a.h.createFlowLogs(w, r)
}

func (a *serverAdapter) VpcCreateInternetGateway(w http.ResponseWriter, r *http.Request) {
	a.h.createInternetGateway(w, r)
}

func (a *serverAdapter) VpcCreateNatGateway(w http.ResponseWriter, r *http.Request) {
	a.h.createNatGateway(w, r)
}

func (a *serverAdapter) VpcCreateNetworkAcl(w http.ResponseWriter, r *http.Request) {
	a.h.createNetworkAcl(w, r)
}

func (a *serverAdapter) VpcCreateNetworkAclEntry(w http.ResponseWriter, r *http.Request, naclId string) {
	a.h.createNetworkAclEntry(w, r)
}

func (a *serverAdapter) VpcCreateRoute(w http.ResponseWriter, r *http.Request, rtbId string) {
	a.h.createVpcRoute(w, r)
}

func (a *serverAdapter) VpcCreateRouteTable(w http.ResponseWriter, r *http.Request) {
	a.h.createRouteTable(w, r)
}

func (a *serverAdapter) VpcCreateSubnet(w http.ResponseWriter, r *http.Request) {
	a.h.createSubnet(w, r)
}

func (a *serverAdapter) VpcCreateVpc(w http.ResponseWriter, r *http.Request) {
	a.h.createVpc(w, r)
}

func (a *serverAdapter) VpcDeleteFlowLogs(w http.ResponseWriter, r *http.Request, flowLogId string) {
	a.h.deleteFlowLogs(w, r)
}

func (a *serverAdapter) VpcDeleteInternetGateway(w http.ResponseWriter, r *http.Request, igwId string) {
	a.h.deleteInternetGateway(w, r)
}

func (a *serverAdapter) VpcDeleteNatGateway(w http.ResponseWriter, r *http.Request, natGwId string) {
	a.h.deleteNatGateway(w, r)
}

func (a *serverAdapter) VpcDeleteNetworkAcl(w http.ResponseWriter, r *http.Request, naclId string) {
	a.h.deleteNetworkAcl(w, r)
}

func (a *serverAdapter) VpcDeleteNetworkAclEntry(w http.ResponseWriter, r *http.Request, naclId string, ruleNumber int) {
	a.h.deleteNetworkAclEntry(w, r)
}

func (a *serverAdapter) VpcDeleteRoute(w http.ResponseWriter, r *http.Request, rtbId string, cidr string) {
	a.h.deleteVpcRoute(w, r)
}

func (a *serverAdapter) VpcDeleteRouteTable(w http.ResponseWriter, r *http.Request, rtbId string) {
	a.h.deleteRouteTable(w, r)
}

func (a *serverAdapter) VpcDeleteSubnet(w http.ResponseWriter, r *http.Request, subnetId string) {
	a.h.deleteSubnet(w, r)
}

func (a *serverAdapter) VpcDeleteVpc(w http.ResponseWriter, r *http.Request, vpcId string) {
	a.h.deleteVpc(w, r)
}

func (a *serverAdapter) VpcDescribeElasticIps(w http.ResponseWriter, r *http.Request) {
	a.h.listElasticIps(w, r)
}

func (a *serverAdapter) VpcDescribeFlowLogs(w http.ResponseWriter, r *http.Request) {
	a.h.listFlowLogs(w, r)
}

func (a *serverAdapter) VpcDescribeInternetGateways(w http.ResponseWriter, r *http.Request) {
	a.h.listInternetGateways(w, r)
}

func (a *serverAdapter) VpcDescribeNatGateways(w http.ResponseWriter, r *http.Request) {
	a.h.listNatGateways(w, r)
}

func (a *serverAdapter) VpcDescribeNetworkAcls(w http.ResponseWriter, r *http.Request) {
	a.h.listNetworkAcls(w, r)
}

func (a *serverAdapter) VpcDescribeRouteTables(w http.ResponseWriter, r *http.Request) {
	a.h.listRouteTables(w, r)
}

func (a *serverAdapter) VpcDescribeSubnets(w http.ResponseWriter, r *http.Request) {
	a.h.listSubnets(w, r)
}

func (a *serverAdapter) VpcDescribeVpcs(w http.ResponseWriter, r *http.Request) {
	a.h.listVpcs(w, r)
}

func (a *serverAdapter) VpcDetachInternetGateway(w http.ResponseWriter, r *http.Request, igwId string) {
	a.h.detachInternetGateway(w, r)
}

func (a *serverAdapter) VpcDisassociateRouteTable(w http.ResponseWriter, r *http.Request, rtbId string) {
	a.h.disassociateRouteTable(w, r)
}

func (a *serverAdapter) VpcReleaseElasticIp(w http.ResponseWriter, r *http.Request, allocationId string) {
	a.h.releaseElasticIp(w, r)
}

// Firehose (generated ServerInterface methods)

func (a *serverAdapter) CreateDeliveryStream(w http.ResponseWriter, r *http.Request) {
	a.h.createDeliveryStream(w, r)
}

func (a *serverAdapter) DeleteDeliveryStream(w http.ResponseWriter, r *http.Request, streamName apiv1.StreamNamePath) {
	a.h.deleteDeliveryStream(w, r)
}

func (a *serverAdapter) DescribeDeliveryStream(w http.ResponseWriter, r *http.Request, streamName apiv1.StreamNamePath) {
	a.h.describeDeliveryStream(w, r)
}

func (a *serverAdapter) ListDeliveryStreams(w http.ResponseWriter, r *http.Request, params apiv1.ListDeliveryStreamsParams) {
	a.h.listDeliveryStreams(w, r)
}

func (a *serverAdapter) ListTagsForDeliveryStream(w http.ResponseWriter, r *http.Request, streamName apiv1.StreamNamePath, params apiv1.ListTagsForDeliveryStreamParams) {
	a.h.listTagsForDeliveryStream(w, r)
}

func (a *serverAdapter) PutDeliveryStreamRecord(w http.ResponseWriter, r *http.Request, streamName apiv1.StreamNamePath) {
	a.h.putDeliveryStreamRecord(w, r)
}

func (a *serverAdapter) StartDeliveryStreamEncryption(w http.ResponseWriter, r *http.Request, streamName apiv1.StreamNamePath) {
	a.h.startDeliveryStreamEncryption(w, r)
}

func (a *serverAdapter) StopDeliveryStreamEncryption(w http.ResponseWriter, r *http.Request, streamName apiv1.StreamNamePath) {
	a.h.stopDeliveryStreamEncryption(w, r)
}

func (a *serverAdapter) TagDeliveryStream(w http.ResponseWriter, r *http.Request, streamName apiv1.StreamNamePath) {
	a.h.tagDeliveryStream(w, r)
}

func (a *serverAdapter) UntagDeliveryStream(w http.ResponseWriter, r *http.Request, streamName apiv1.StreamNamePath, params apiv1.UntagDeliveryStreamParams) {
	a.h.untagDeliveryStream(w, r)
}

func (a *serverAdapter) UpdateDestination(w http.ResponseWriter, r *http.Request, streamName apiv1.StreamNamePath) {
	a.h.updateDestination(w, r)
}
