#!/usr/bin/env node
import * as cdk from 'aws-cdk-lib';
import {CdkStack, CdkStackProps} from '../lib/cdk-stack';

const app = new cdk.App();

const resolveProps = <T extends Record<string, any>>(props: T): T => {
    const resolved: Record<string, any> = {};
    for (const [key, value] of Object.entries(props)) {
        if (typeof value === 'string') {
            // Replace ${envVar} placeholders with their values from process.env
            resolved[key] = value.replace(/\${(\w+)}/g, (_, name) => {
                const envValue = process.env[name];
                if (!envValue) {
                    throw new Error(`Environment variable ${name} is not set`);
                }
                return envValue;
            });
        } else if (typeof value === 'object' && value !== null) {
            // Recursively resolve nested objects
            resolved[key] = resolveProps(value);
        } else {
            // Handle other types (e.g., numbers, booleans) as-is
            resolved[key] = value;
        }
    }
    return resolved as T;
}

function initProps(env: string) {
    if (env == 'prod') {
        return resolveProps({
            /* If you don't specify 'env', this stack will be environment-agnostic.
             * Account/Region-dependent features and context lookups will not work,
             * but a single synthesized template can be deployed anywhere. */

            /* Uncomment the next line to specialize this stack for the AWS Account
             * and Region that are implied by the current CLI configuration. */
            // env: { account: process.env.CDK_DEFAULT_ACCOUNT, region: process.env.CDK_DEFAULT_REGION },

            /* Uncomment the next line if you know exactly what Account and Region you
             * want to deploy the stack to. */
            env: {account: '350967406752', region: 'us-east-1'},

            /* For more information, see https://docs.aws.amazon.com/cdk/latest/guide/environments.html */
            userPoolId: 'us-east-1_e0ObnQ9ps',
            cognitoDomain: 'auth.myarenasports.com',
            domainName: "myarenasports.com",
            apiDomainName: "api.myarenasports.com",
            assetBucket: 'myarena-prod-assets',
            envName: env,
        } as CdkStackProps)
    } else {
        return resolveProps({
            /* If you don't specify 'env', this stack will be environment-agnostic.
             * Account/Region-dependent features and context lookups will not work,
             * but a single synthesized template can be deployed anywhere. */

            /* Uncomment the next line to specialize this stack for the AWS Account
             * and Region that are implied by the current CLI configuration. */
            // env: { account: process.env.CDK_DEFAULT_ACCOUNT, region: process.env.CDK_DEFAULT_REGION },

            /* Uncomment the next line if you know exactly what Account and Region you
             * want to deploy the stack to. */
            env: {account: '678465204777', region: 'us-east-1'},

            /* For more information, see https://docs.aws.amazon.com/cdk/latest/guide/environments.html */
            userPoolId: 'us-east-1_cljs6sSl3',
            cognitoDomain: 'auth-dev.myarena.dev',
            domainName: "myarena.dev",
            apiDomainName: "api.myarena.dev",
            assetBucket: 'myarena-assets',
            envName: env,
        } as CdkStackProps)
    }

}

const props: CdkStackProps = initProps(process.env.ENV ?? 'dev')

new CdkStack(app, 'CdkStack', props);