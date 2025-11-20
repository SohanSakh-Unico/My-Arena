import * as cdk from 'aws-cdk-lib';
import * as lambda from 'aws-cdk-lib/aws-lambda';
import * as apigateway from 'aws-cdk-lib/aws-apigateway';
import * as route53 from 'aws-cdk-lib/aws-route53';
import * as targets from 'aws-cdk-lib/aws-route53-targets';
import * as acm from 'aws-cdk-lib/aws-certificatemanager';
import * as logs from 'aws-cdk-lib/aws-logs';
import * as iam from 'aws-cdk-lib/aws-iam';
import * as cognito from 'aws-cdk-lib/aws-cognito';
import * as dynamodb from 'aws-cdk-lib/aws-dynamodb';
import * as s3 from 'aws-cdk-lib/aws-s3';

import {Construct} from 'constructs';
import {StaticWebsiteConstruct} from "../static-website-infra/static-website-construct";
import * as path from 'path';
import * as aws_secretsmanager from 'aws-cdk-lib/aws-secretsmanager';
import * as ec2 from 'aws-cdk-lib/aws-ec2';
import * as ecs from 'aws-cdk-lib/aws-ecs';
import * as events from 'aws-cdk-lib/aws-events';
import * as eventsTargets from 'aws-cdk-lib/aws-events-targets';

// import * as sqs from 'aws-cdk-lib/aws-sqs';

export interface CdkStackProps extends cdk.StackProps {
    userPoolId: string;
    cognitoDomain: string;
    domainName: string;
    apiDomainName: string;
    assetBucket: string;
    envName: string;
}

export class CdkStack extends cdk.Stack {
    constructor(scope: Construct, id: string, props: CdkStackProps) {
        super(scope, id, {
            ...props,
            env: {
                account: process.env.CDK_DEFAULT_ACCOUNT,
                region: process.env.CDK_DEFAULT_REGION
            },
        });


        const logGroup = new logs.LogGroup(this, 'BackendLambdaLogs', {
            logGroupName: '/aws/lambda/BackendLambda',
            retention: logs.RetentionDays.ONE_WEEK,
            removalPolicy: cdk.RemovalPolicy.DESTROY
        });

        // Create DynamoDB table
        const myArenaTable = new dynamodb.Table(this, 'MyArenaTable', {
            tableName: 'MyArenaTable',
            partitionKey: {name: 'PK', type: dynamodb.AttributeType.STRING},
            sortKey: {name: 'SK', type: dynamodb.AttributeType.STRING},
            billingMode: dynamodb.BillingMode.PAY_PER_REQUEST,
            removalPolicy: cdk.RemovalPolicy.RETAIN, // RETAIN to prevent accidental deletion
        });

        // Add GSI for EntityType to enable querying by entity type
        myArenaTable.addGlobalSecondaryIndex({
            indexName: 'EntityTypeIndex',
            partitionKey: {name: 'EntityType', type: dynamodb.AttributeType.STRING},
            sortKey: {name: 'SK', type: dynamodb.AttributeType.STRING},
        });

        // Add GSI for sorting by name
        myArenaTable.addGlobalSecondaryIndex({
            indexName: 'EntityTypeNameIndex',
            partitionKey: {name: 'EntityType', type: dynamodb.AttributeType.STRING},
            sortKey: {name: 'Name', type: dynamodb.AttributeType.STRING},
        });

        // Add GSI for querying games by date
        myArenaTable.addGlobalSecondaryIndex({
            indexName: 'EntityTypeDateIndex',
            partitionKey: {name: 'EntityType', type: dynamodb.AttributeType.STRING},
            sortKey: {name: 'Date', type: dynamodb.AttributeType.STRING},
        });

        // Add a generic reusable secondary index
        myArenaTable.addGlobalSecondaryIndex({
            indexName: 'GSI2',
            partitionKey: {name: 'PK2', type: dynamodb.AttributeType.STRING},
            sortKey: {name: 'SK2', type: dynamodb.AttributeType.STRING},
        });

        const asset_bucket = new s3.Bucket(this, 'AssetBucket', {
            bucketName: props.assetBucket,
            removalPolicy: cdk.RemovalPolicy.DESTROY,
        })


        const apiKeySecret = aws_secretsmanager.Secret.fromSecretNameV2(this, 'GooglePlacesApiKeySecret', `myarena/${props.envName}/GOOGLE_PLACES_API_KEY`);

        const [api_client_secret, api_refresh_token, sheets_api_key, sports_api_key, google_api_client_id] = [
            `myarena/${props.envName}/GOOGLE_API_CLIENT_SECRET`,
            `myarena/${props.envName}/GOOGLE_API_REFRESH_TOKEN`,
            `myarena/${props.envName}/GOOGLE_SHEETS_API_KEY`,
            `myarena/${props.envName}/SPORTS_API_KEY`,
            `myarena/${props.envName}/GOOGLE_API_CLIENT_ID`,
        ].map(secretName => aws_secretsmanager.Secret.fromSecretNameV2(this, secretName.replace("/", "_"), secretName))

        /*
          googleApiApiKey: string;
    googleApiClientSecret: string;
    googleApiRefreshToken: string;
    googleSheetsApiKey: string;
    sportsApiKey: string;
         */
        /*
        
        // Create SNS topic for push notifications
        const pushNotificationTopic = new sns.Topic(this, 'PushNotificationTopic', {
            displayName: 'MyArena Push Notifications',
            topicName: 'MyArenaPushNotifications',
        });
        
        // Configure the SNS topic for Apple Push Notification Service (APNS)
        const apnsPlatformApplication = new sns_apn.CfnPlatformApplication(this, 'APNSPlatformApplication', {
            name: 'MyArenaAPNSApp',
            platform: 'APNS',
            attributes: {
                PlatformCredential: '{{resolve:secretsmanager:myarena/apns/certificate:SecretString}}',
                PlatformPrincipal: '{{resolve:secretsmanager:myarena/apns/privatekey:SecretString}}',
            }
        });
*/

        const backendLambda = new lambda.Function(this, 'BackendLambda', {
            runtime: lambda.Runtime.PROVIDED_AL2023,
            architecture: lambda.Architecture.ARM_64,
            handler: 'main',
            logGroup: logGroup,
            timeout: cdk.Duration.seconds(120),
            environment: {
                USER_POOL_ID: props.userPoolId,
                ASSETS_BUCKET: asset_bucket.bucketName,
                GOOGLE_PLACES_API_KEY_SECRET_ARN: apiKeySecret.secretArn,
                COGNITO_DOMAIN: props.cognitoDomain,
                //PUSH_NOTIFICATION_TOPIC_ARN: pushNotificationTopic.topicArn,
            },
            code: lambda.Code.fromAsset('../backend-lambda', {
                bundling: {
                    image: lambda.Runtime.PROVIDED_AL2023.bundlingImage,
                    environment: {
                        GOPATH: '/tmp/go',
                        GOROOT: '/usr/local/go',
                        // GOSUMDB: 'off',
                        GOPROXY: 'direct',
                        GOCACHE: '/tmp/go-cache'
                    },
                    volumes: [
                        {
                            hostPath: './build-cache',
                            containerPath: '/tmp/go-cache',
                        },
                        {
                            hostPath: './build-cache2',
                            containerPath: '/tmp/go',
                        }
                    ],
                    command: [
                        'bash', '-c', [
                            'mkdir -p /tmp/go/pkg /tmp/go/bin /tmp/go-cache',
                            'go mod download',
                            'go build -o /asset-output/main main.go',
                            'cp bootstrap /asset-output/',
                            'cp openapi.yaml /asset-output/',
                            'chmod +x /asset-output/bootstrap',
                        ].join(' && '),
                    ],
                },
            }),
        });

        apiKeySecret.grantRead(backendLambda);

        asset_bucket.grantReadWrite(backendLambda);
        // Grant the Lambda function permissions to access the DynamoDB table
        myArenaTable.grantReadWriteData(backendLambda);

        // Grant the Lambda function permissions to publish to the SNS topic
        //pushNotificationTopic.grantPublish(backendLambda);

        const userPool = cognito.UserPool.fromUserPoolId(this, 'ImportedUserPool', props.userPoolId);

        userPool.grant(backendLambda,
            'cognito-idp:AdminGetUser',
            'cognito-idp:ListUsers',
            'cognito-idp:ListUsersInGroup',
            'cognito-idp:GetGroup',
            'cognito-idp:GetUserAttributeVerificationCode',
            'cognito-idp:ListGroups',
            'cognito-idp:DescribeUserPool',
            'cognito-idp:GetUserPoolMfaConfig',
            'cognito-idp:AdminListGroupsForUser'
        );


        // ECS cluster and scheduled task to run backend-lambda/main.go as a CLI importer
        const vpc = ec2.Vpc.fromLookup(this, 'DefaultVpc', {isDefault: true});

        const cluster = new ecs.Cluster(this, 'MyArenaCluster', {
            vpc,
        });

        const ecsTaskRole = new iam.Role(this, 'EcsTaskRole', {
            assumedBy: new iam.ServicePrincipal('ecs-tasks.amazonaws.com'),
            description: 'Role for ECS task running data import',
        });

        // Grant the ECS task the same permissions as the Lambda
        apiKeySecret.grantRead(ecsTaskRole);

        api_client_secret.grantRead(ecsTaskRole)
        api_refresh_token.grantRead(ecsTaskRole)
        sheets_api_key.grantRead(ecsTaskRole)
        sports_api_key.grantRead(ecsTaskRole)
        google_api_client_id.grantRead(ecsTaskRole)


        asset_bucket.grantReadWrite(ecsTaskRole);
        myArenaTable.grantReadWriteData(ecsTaskRole);
        userPool.grant(ecsTaskRole,
            'cognito-idp:AdminGetUser',
            'cognito-idp:ListUsers',
            'cognito-idp:ListUsersInGroup',
            'cognito-idp:GetGroup',
            'cognito-idp:GetUserAttributeVerificationCode',
            'cognito-idp:ListGroups',
            'cognito-idp:DescribeUserPool',
            'cognito-idp:GetUserPoolMfaConfig',
            'cognito-idp:AdminListGroupsForUser'
        );

        const ecsLogGroup = new logs.LogGroup(this, 'EcsImportLogs', {
            logGroupName: '/aws/ecs/MyArenaImport',
            retention: logs.RetentionDays.ONE_WEEK,
            removalPolicy: cdk.RemovalPolicy.DESTROY,
        });

        const taskDefinition = new ecs.FargateTaskDefinition(this, 'ImportTaskDefinition', {
            cpu: 512,
            memoryLimitMiB: 1024,
            taskRole: ecsTaskRole,
        });

        const importContainer = taskDefinition.addContainer('ImportContainer', {
            image: ecs.ContainerImage.fromAsset('../backend-lambda'),
            logging: ecs.LogDriver.awsLogs({
                logGroup: ecsLogGroup,
                streamPrefix: 'import',
            }),
            environment: {
                USER_POOL_ID: props.userPoolId,
                ASSETS_BUCKET: asset_bucket.bucketName,
                GOOGLE_PLACES_API_KEY_SECRET_ARN: apiKeySecret.secretArn,
                api_client_secret_arn: api_client_secret.secretArn,
                api_refresh_token_arn: api_refresh_token.secretArn,
                sheets_api_key_arn: sheets_api_key.secretArn,
                sports_api_key_arn: sports_api_key.secretArn,
                google_api_client_id_arn: google_api_client_id.secretArn,
                COGNITO_DOMAIN: props.cognitoDomain,
            },
        });

        // Schedule to run every 5 minutes with the required command arguments
        const rule = new events.Rule(this, 'ImportSchedule', {
            schedule: events.Schedule.rate(cdk.Duration.minutes(5)),
        });

        rule.addTarget(new eventsTargets.EcsTask({
            cluster,
            taskDefinition,
            subnetSelection: {subnetType: ec2.SubnetType.PUBLIC},
            assignPublicIp: true,
            containerOverrides: [
                {
                    containerName: importContainer.containerName,
                    command: ['--import', '--games'],
                },
            ],
        }));

        const ruleLeagues = new events.Rule(this, 'ImportLeagueSchedule', {
            schedule: events.Schedule.rate(cdk.Duration.days(1)),
        });

        ruleLeagues.addTarget(new eventsTargets.EcsTask({
            cluster,
            taskDefinition,
            subnetSelection: {subnetType: ec2.SubnetType.PUBLIC},
            assignPublicIp: true,
            containerOverrides: [
                {
                    containerName: importContainer.containerName,
                    command: ['--import', '--leagues', '--country_id', '5'],
                },
            ],
        }));

        const hostedZone = route53.HostedZone.fromLookup(this, 'HostedZone', {
            domainName: props.domainName,
        });

        const certificate = new acm.Certificate(this, 'Certificate', {
            domainName: props.apiDomainName,
            validation: acm.CertificateValidation.fromDns(hostedZone)
        });

        const apiLogGroup = new logs.LogGroup(this, 'ApiGatewayLogs', {
            logGroupName: '/aws/apigateway/BackendApi',
            retention: logs.RetentionDays.ONE_WEEK,
            removalPolicy: cdk.RemovalPolicy.DESTROY
        });

        // Create IAM role for API Gateway CloudWatch Logs
        const apiGatewayCloudWatchRole = new iam.Role(this, 'ApiGatewayCloudWatchRole', {
            assumedBy: new iam.ServicePrincipal('apigateway.amazonaws.com'),
            managedPolicies: [
                iam.ManagedPolicy.fromAwsManagedPolicyName('service-role/AmazonAPIGatewayPushToCloudWatchLogs')
            ]
        });

        // Create account-level settings for API Gateway
        new apigateway.CfnAccount(this, 'ApiGatewayAccount', {
            cloudWatchRoleArn: apiGatewayCloudWatchRole.roleArn
        });


        const authorizer = new apigateway.CognitoUserPoolsAuthorizer(this, 'CognitoAuthorizer', {
            cognitoUserPools: [userPool]
        });

        const api = new apigateway.RestApi(this, 'BackendApi', {
            restApiName: 'Backend Service',
            description: 'This is the Backend API Gateway',
            domainName: {
                domainName: props.apiDomainName,
                certificate: certificate
            },
            deployOptions: {
                accessLogDestination: new apigateway.LogGroupLogDestination(apiLogGroup),
                accessLogFormat: apigateway.AccessLogFormat.jsonWithStandardFields(),
                loggingLevel: apigateway.MethodLoggingLevel.INFO,
                dataTraceEnabled: true,
                metricsEnabled: true,
            },
            defaultMethodOptions: {
                authorizer,
                authorizationType: apigateway.AuthorizationType.COGNITO
            }
        });


        const integration = new apigateway.LambdaIntegration(backendLambda);

        api.root.addProxy({
            defaultIntegration: integration,
            anyMethod: true
        });

        // Publicly accessible: /openapi.yaml
        const openapiResource = api.root.resourceForPath('openapi.yaml');
        openapiResource.addMethod('GET', integration, {
            authorizationType: apigateway.AuthorizationType.NONE
        });

        const playgroundResource = api.root.resourceForPath('playground');
        playgroundResource.addMethod('GET', integration, {
            authorizationType: apigateway.AuthorizationType.NONE
        });
        playgroundResource.addMethod('HEAD', integration, {
            authorizationType: apigateway.AuthorizationType.NONE
        });
        playgroundResource.addMethod('OPTIONS', integration, {
            authorizationType: apigateway.AuthorizationType.NONE
        });


        new route53.ARecord(this, 'ApiDomainRecord', {
            zone: hostedZone,
            target: route53.RecordTarget.fromAlias(new targets.ApiGateway(api)),
            recordName: props.apiDomainName
        });


        new StaticWebsiteConstruct(this, 'StaticWebsite', {
            domainName: props.domainName,
            hostedZoneId: hostedZone.hostedZoneId,
            nuxtConfig: {
                projectPath: path.resolve('/', path.join(__dirname, "../../website/myarena"))
            },
            content: path.resolve('/', path.join(__dirname, "../../website"))
        })
    }
}
