# MyArena Backend CDK Project

This project contains the AWS CDK infrastructure code for the MyArena backend services.

The `cdk.json` file tells the CDK Toolkit how to execute your app.

## Infrastructure Components

* **Lambda Function**: Go-based REST API proxy
* **API Gateway**: Exposes the Lambda function as a REST API
* **CloudWatch Logs**: Configured for both Lambda and API Gateway
* **Route53**: DNS configuration for the API domain
* **ACM**: SSL certificate for the API domain

## CloudWatch Logs Configuration

The stack includes an IAM role for API Gateway to write logs to CloudWatch. This is required for API Gateway logging to work properly. The role is created with the AWS managed policy `service-role/AmazonAPIGatewayPushToCloudWatchLogs` and is associated with the API Gateway account settings.

## Useful commands

* `npm run build`   compile typescript to js
* `npm run watch`   watch for changes and compile
* `npm run test`    perform the jest unit tests
* `npx cdk deploy`  deploy this stack to your default AWS account/region
* `npx cdk diff`    compare deployed stack with current state
* `npx cdk synth`   emits the synthesized CloudFormation template
