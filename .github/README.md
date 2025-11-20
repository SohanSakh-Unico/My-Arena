# GitHub Actions Workflows

This directory contains GitHub Actions workflows for automating various tasks in the MyArena backend project.

## CDK Deployment Workflow

The `cdk-deploy.yml` workflow automates the deployment of the AWS CDK stack. It runs when changes are pushed to the main branch or when manually triggered via the Actions tab.

### Prerequisites

Before using this workflow, you need to set up the following:

1. **AWS OIDC role for GitHub Actions**:
   - Configure GitHub OIDC federation in your AWS account (no long‑lived user keys).
   - Create an IAM role that can be assumed by GitHub Actions using WebIdentity (see trust policy below).
   - The role should have permissions to deploy CloudFormation stacks and all resources defined in your CDK stack.

2. **GitHub Repository Secrets**:
   - `AWS_ROLE_TO_ASSUME_DEV`: The ARN of the IAM role to assume (e.g., `arn:aws:iam::123456789012:role/GitHubActionsRole`). This is what the workflow currently uses.
   - `SLACK_WEBHOOK_URL`: The webhook URL for Slack notifications (see Slack Notification Setup below)
   - Optional (only if you encrypt with age): `AGE_PRIVATE_KEY` containing the age private key used by SOPS (see SOPS section).

Note: App/runtime configuration like USER_POOL_ID and other CDK parameters should be stored in cdk/.env and committed only in encrypted form as cdk/.env.enc via SOPS (see below), rather than as GitHub secrets.

### Setting up AWS IAM Role for GitHub Actions

1. Create a new IAM role in your AWS account with the following trust policy:
   ```json
   {
     "Version": "2012-10-17",
     "Statement": [
       {
         "Effect": "Allow",
         "Principal": {
           "Federated": "arn:aws:iam::123456789012:oidc-provider/token.actions.githubusercontent.com"
         },
         "Action": "sts:AssumeRoleWithWebIdentity",
         "Condition": {
           "StringEquals": {
             "token.actions.githubusercontent.com:aud": "sts.amazonaws.com"
           },
           "StringLike": {
             "token.actions.githubusercontent.com:sub": "repo:YourOrganization/myarena-backend:*"
           }
         }
       }
     ]
   }
   ```

2. Attach the necessary policies to this role:
   - `AmazonS3FullAccess`
   - `AmazonDynamoDBFullAccess`
   - `AmazonAPIGatewayAdministrator`
   - `AmazonCognitoPowerUser`
   - `AWSLambda_FullAccess`
   - `AmazonRoute53FullAccess`
   - `CloudWatchLogsFullAccess`
   - `IAMFullAccess`
   - `AWSCloudFormationFullAccess`

   Note: In a production environment, you should create more restrictive custom policies.

### Manual Deployment

You can manually trigger the workflow from the GitHub Actions tab. When doing so, you can select the environment to deploy to (production or staging).

### Slack Notification Setup

To receive Slack notifications after successful deployments:

1. Create a Slack App in your workspace:
   - Go to [Slack API](https://api.slack.com/apps) and click "Create New App"
   - Choose "From scratch" and provide a name and workspace
   - Navigate to "Incoming Webhooks" and toggle "Activate Incoming Webhooks" to On
   - Click "Add New Webhook to Workspace" and select the channel where notifications should be sent
   - Copy the Webhook URL provided

2. Add the Webhook URL as a GitHub repository secret:
   - Go to your GitHub repository → Settings → Secrets and variables → Actions
   - Click "New repository secret"
   - Name: `SLACK_WEBHOOK_URL`
   - Value: The webhook URL you copied from Slack
   - Click "Add secret"

### Workflow Details

The workflow performs the following steps:
1. Uses an arm64-spot runner and checks out the code
2. Sets up Node.js 18 with npm caching for cdk/package-lock.json
3. Restores/saves build caches in cdk/build-cache and cdk/build-cache2
4. Configures AWS credentials via GitHub OIDC and assumes the role from `AWS_ROLE_TO_ASSUME_DEV`
5. Installs SOPS and, if cdk/.env.enc exists, decrypts it to cdk/.env using either AGE or AWS KMS
6. Runs `npm ci` in the cdk folder
7. Sources cdk/.env (if present) and deploys the CDK stack with `npx cdk deploy --require-approval never`
8. Sends a Slack notification upon successful deployment with a link to the workflow run

Manual runs support an `environment` input (staging or production) which is included in the Slack message. The current workflow deploys the stack configured in the repo; use branch-specific env files or parameters if you need different targets.

## Managing CDK Secrets with SOPS (git-friendly)

This repository supports storing encrypted secrets in git using SOPS with either AWS KMS or age. During CI, workflows will decrypt cdk/.env.enc (if present) using the configured AWS credentials (KMS) or an AGE private key, and then source the resulting cdk/.env for CDK.

What you get:
- Secrets in-repo as encrypted files (safe to commit).
- Decryption happens only in CI using AWS KMS (preferred) or AGE.
- Backward compatible: if no encrypted file is present, workflows fall back to existing GitHub Secrets.

### Option A: Use AWS KMS (recommended)

Prerequisites:
- An AWS KMS key in the target account/region.
- The GitHub Actions AWS role must have permission to use this key (at minimum kms:Decrypt; kms:Encrypt is useful for local encryption via the same role or a developer IAM principal).

1. Prepare a plaintext env file for CDK (do not commit it)
   - File: cdk/.env
   - Example content:
     - USER_POOL_ID=us-east-1_abcdef
     - COGNITO_DOMAIN=auth.example.com
     - DOMAIN_NAME=example.com
     - API_DOMAIN_NAME=api.example.com
     - GOOGLE_PLACES_API_KEY=your-api-key
     - GOOGLE_SHEETS_API_KEY=...
     - GOOGLE_SHEET_SPREADSHEET_ID=...
     - ASSET_BUCKET=myarena-assets-bucket

2. Encrypt with SOPS using your KMS key ARN
   - Replace KMS_KEY_ARN with your key ARN (e.g., arn:aws:kms:us-east-1:123456789012:key/uuid):
     - sops --encrypt --kms KMS_KEY_ARN cdk/.env > cdk/.env.enc
   - Commit cdk/.env.enc to the repo
   - Ensure cdk/.env is git-ignored at the repository root

3. CI behavior with KMS
   - Workflows install sops and, if cdk/.env.enc exists, run: sops --decrypt cdk/.env.enc > cdk/.env
   - sops will use the configured AWS credentials in the workflow to call KMS Decrypt.
   - Ensure the assumed AWS role has permission on the KMS key (key policy or grants).

Example IAM permissions to attach to the GitHub Actions role (adjust resource ARN):
- Action: ["kms:Decrypt", "kms:DescribeKey"]
- Resource: "arn:aws:kms:us-east-1:123456789012:key/your-key-uuid"

Note: The KMS key policy must also allow this principal (role) to use the key.

### Option B: Use age (alternative)

1. Generate an age keypair locally
   - Install age and sops
   - Run:
     - age-keygen -o agekey.txt
     - cat agekey.txt  # copy the private key for GitHub and the public key (starts with age1...)

2. Add private key to GitHub repository secrets
   - Settings → Secrets and variables → Actions → New repository secret
   - Name: AGE_PRIVATE_KEY
   - Value: full content of agekey.txt

3. Encrypt with SOPS using your public age key
   - Replace AGE_RECIPIENT with your public key (age1...):
     - sops --encrypt --age AGE_RECIPIENT cdk/.env > cdk/.env.enc
   - Commit cdk/.env.enc to the repo
   - Ensure cdk/.env is git-ignored at the repository root

### CI behavior summary
- If cdk/.env.enc exists, the workflows attempt to decrypt it.
  - If AGE_PRIVATE_KEY is provided, sops will use age.
  - Otherwise, sops will use AWS KMS via the configured AWS credentials.
- After decryption, the workflows source cdk/.env before running CDK.
- If the encrypted file is absent, workflows fall back to existing GitHub Secrets (e.g., GOOGLE_PLACES_API_KEY).

Notes:
- You can create environment-specific files (e.g., cdk/.env.staging, cdk/.env.production) and choose one to encrypt as cdk/.env.enc for each branch or use multiple .env.enc files with small workflow tweaks.
- Prefer using AWS Secrets Manager at runtime from CDK constructs for app/runtime secrets; SOPS covers deployment-time inputs and config in source control.
