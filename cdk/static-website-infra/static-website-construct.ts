import * as cdk from 'aws-cdk-lib';
import {IgnoreMode} from 'aws-cdk-lib';
import * as s3 from 'aws-cdk-lib/aws-s3';
import * as cloudfront from 'aws-cdk-lib/aws-cloudfront';
import {FunctionEventType} from 'aws-cdk-lib/aws-cloudfront';
import * as origins from 'aws-cdk-lib/aws-cloudfront-origins';
import * as route53 from 'aws-cdk-lib/aws-route53';
import * as targets from 'aws-cdk-lib/aws-route53-targets';
import * as acm from 'aws-cdk-lib/aws-certificatemanager';
import * as s3deploy from 'aws-cdk-lib/aws-s3-deployment';
import * as iam from 'aws-cdk-lib/aws-iam';
import {Construct} from 'constructs';
import {execSync} from "child_process";

export interface StaticWebsiteProps {
    /**
     * The domain name for the static website
     * @example "example.com"
     */
    domainName: string;

    /**
     * Optional subdomain for the static website
     * @example "www" would result in "www.example.com"
     * @default undefined - uses the apex domain
     */
    subdomain?: string;

    /**
     * The Route53 hosted zone ID for the domain
     * If not provided, you'll need to manually configure DNS
     */
    hostedZoneId?: string;

    /**
     * The ARN of an existing ACM certificate
     * If not provided, a new certificate will be created
     */
    certificateArn?: string;

    /**
     * The path of the website content
     */
    content: string;

    /**
     * Configuration for Nuxt site
     */
    nuxtConfig?: {
        /**
         * The path to the Nuxt project
         */
        projectPath: string;
    };
}

export class StaticWebsiteConstruct extends Construct {
    /**
     * The S3 bucket that hosts the static website content
     */
    public readonly bucket: s3.Bucket;

    /**
     * The CloudFront distribution that serves the static website
     */
    public readonly distribution: cloudfront.Distribution;

    /**
     * The full domain name of the static website
     * @example "www.example.com" or "example.com"
     */
    public readonly websiteDomain: string;

    constructor(scope: Construct, id: string, props: StaticWebsiteProps) {
        super(scope, id);

        // Determine the full domain name
        this.websiteDomain = props.subdomain
            ? `${props.subdomain}.${props.domainName}`
            : props.domainName;

        // Create an S3 bucket to host the static website content
        this.bucket = new s3.Bucket(this, 'WebsiteBucket', {
            bucketName: this.websiteDomain.replace(/\./g, '-'),
            blockPublicAccess: s3.BlockPublicAccess.BLOCK_ALL, // Block public access for security
            removalPolicy: cdk.RemovalPolicy.RETAIN, // Retain the bucket on stack deletion to prevent data loss
            encryption: s3.BucketEncryption.S3_MANAGED, // Enable server-side encryption
            versioned: true, // Enable versioning for content recovery
        });


        // Get or create an ACM certificate for HTTPS
        let certificate: acm.ICertificate;

        if (props.certificateArn) {
            // Use an existing certificate if provided
            certificate = acm.Certificate.fromCertificateArn(
                this, 'Certificate', props.certificateArn
            );
        } else if (props.hostedZoneId) {
            // Create a new certificate if we have a hosted zone
            const hostedZone = route53.HostedZone.fromLookup(this, 'HostedZoneRoot', {
                domainName: props.domainName,
            });

            certificate = new acm.Certificate(this, 'SiteCertificate', {
                domainName: this.websiteDomain,
                validation: acm.CertificateValidation.fromDns(hostedZone)
            });
        } else {
            throw new Error('Either certificateArn or hostedZoneId must be provided');
        }

        const oac = new cloudfront.S3OriginAccessControl(this, 'OAC');

        const origin = origins.S3BucketOrigin.withOriginAccessControl(this.bucket, oac)

        // Create S3 bucket for CloudFront logs
        const logBucket = new s3.Bucket(this, 'LogsBucket', {
            bucketName: `${this.websiteDomain.replace(/\./g, '-')}-logs`,
            blockPublicAccess: s3.BlockPublicAccess.BLOCK_ALL,
            lifecycleRules: [
                {
                    expiration: cdk.Duration.days(30), // Retain logs for 30 days
                },
            ],
            removalPolicy: cdk.RemovalPolicy.DESTROY,
            autoDeleteObjects: true,
            accessControl: s3.BucketAccessControl.LOG_DELIVERY_WRITE,
        });

        // Create the CloudFront distribution
        this.distribution = new cloudfront.Distribution(this, 'Distribution', {
            defaultRootObject: 'index.html',
            domainNames: [this.websiteDomain],
            certificate,
            defaultBehavior: {
                origin,
                compress: true,
                allowedMethods: cloudfront.AllowedMethods.ALLOW_GET_HEAD_OPTIONS,
                viewerProtocolPolicy: cloudfront.ViewerProtocolPolicy.REDIRECT_TO_HTTPS,
                cachePolicy: cloudfront.CachePolicy.CACHING_OPTIMIZED,
                functionAssociations: [
                    {
                        eventType: FunctionEventType.VIEWER_REQUEST,
                        function: new cloudfront.Function(this, 'Function', {
                            code: cloudfront.FunctionCode.fromInline(`
                                function handler(event) {
                                    var request = event.request;
                                    var uri = request.uri;
                                    
                                    // Check whether the URI is missing a file name.
                                    if (uri.endsWith('/')) {
                                        request.uri += 'index.html';
                                    } 
                                    // Check whether the URI is missing a file extension.
                                    else if (!uri.includes('.')) {
                                        request.uri += '/index.html';
                                    }
                                  
                                    return request;
                                }
                            `),
                        })
                    }
                ],
            },
            errorResponses: [
                {
                    httpStatus: 404,
                    responseHttpStatus: 200,
                    responsePagePath: '/index.html', // For SPA routing
                    ttl: cdk.Duration.minutes(0),
                },
            ],

            priceClass: cloudfront.PriceClass.PRICE_CLASS_100, // Use only North America and Europe edge locations
            additionalBehaviors: {},
            enableLogging: true,
            logBucket: logBucket,
            logFilePrefix: 'cloudfront-logs/',
        });

        // Grant CloudFront permissions to write logs
        logBucket.addToResourcePolicy(new iam.PolicyStatement({
            actions: ['s3:PutObject'],
            principals: [new iam.ServicePrincipal('cloudfront.amazonaws.com')],
            resources: [logBucket.arnForObjects('*')],
            conditions: {
                StringEquals: {
                    'aws:SourceArn': `arn:aws:cloudfront::${cdk.Aws.ACCOUNT_ID}:distribution/${this.distribution.distributionId}`,
                },
            },
        }));


        this.bucket.addToResourcePolicy(new iam.PolicyStatement({
            actions: ['s3:GetObject'],
            resources: [this.bucket.arnForObjects('*')],
            principals: [new iam.ServicePrincipal('cloudfront.amazonaws.com')],
            conditions: {
                StringEquals: {
                    'AWS:SourceArn': `arn:aws:cloudfront::${cdk.Aws.ACCOUNT_ID}:distribution/${this.distribution.distributionId}`,
                },
            },
        }));

        // Build Nuxt site if configured
        if (props.nuxtConfig) {
            const {execSync} = require('child_process');
            const path = require('path');

            // Navigate to Nuxt project directory and run build
            const currentDir = process.cwd();
            process.chdir(props.nuxtConfig.projectPath);
            execSync('npm install', {stdio: 'inherit'});
            execSync('npm run build', {stdio: 'inherit'});
            execSync('npm run generate', {stdio: 'inherit'});
            process.chdir(currentDir);

            // Use the generated static files
            new s3deploy.BucketDeployment(this, 'DeployWebsite', {
                sources: [s3deploy.Source.asset(path.join(props.nuxtConfig.projectPath, '.output/public'), {
                    ignoreMode: IgnoreMode.GIT
                })],
                destinationBucket: this.bucket,
                distribution: this.distribution,
                distributionPaths: ['/*'],
            });
        } else {
            // Deploy regular website content to the bucket
            new s3deploy.BucketDeployment(this, 'DeployWebsite', {
                sources: [s3deploy.Source.asset(props.content, {
                    ignoreMode: IgnoreMode.GIT
                })],
                destinationBucket: this.bucket,
                distribution: this.distribution,
                distributionPaths: ['/*'],
            });
        }


        // Create Route53 alias record if hosted zone is provided
        if (props.hostedZoneId) {
            const hostedZone = route53.HostedZone.fromHostedZoneAttributes(
                this, 'HostedZone', {
                    hostedZoneId: props.hostedZoneId,
                    zoneName: props.domainName,
                }
            );

            new route53.ARecord(this, 'AliasRecord', {
                zone: hostedZone,
                recordName: props.subdomain, //|| '@', // '@' is the apex domain
                target: route53.RecordTarget.fromAlias(
                    new targets.CloudFrontTarget(this.distribution)
                ),
            });
        }

        // Output the distribution URL and bucket name
        new cdk.CfnOutput(this, 'DistributionDomainName', {
            value: this.distribution.distributionDomainName,
            description: 'The domain name of the CloudFront distribution',
        });

        new cdk.CfnOutput(this, 'BucketName', {
            value: this.bucket.bucketName,
            description: 'The name of the S3 bucket hosting the static website',
        });

        new cdk.CfnOutput(this, 'WebsiteDomain', {
            value: this.websiteDomain,
            description: 'The domain name of the static website',
        });
    }
}