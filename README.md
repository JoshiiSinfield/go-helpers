![GitHub issues](https://img.shields.io/github/issues-raw/JoshiiSinfield/go-helpers)
![GitHub release (latest by date)](https://img.shields.io/github/v/release/JoshiiSinfield/go-helpers)
![Build and Release a Version](https://github.com/JoshiiSinfield/go-helpers/workflows/Build%20and%20Release%20a%20Version/badge.svg)

# Go Helpers

A selection of helper functions for go that I find myself using frequently.

Currently available for   
* S3  
* Session  
* STS  
* aws-lambda-go events helpers
* Terratest Terraform options

Will be adding more as I need/create them

## Install

```sh
go get github.com/JoshiiSinfield/go-helpers/v2
```

## Upgrading from v1

v2 uses [aws-sdk-go-v2](https://github.com/aws/aws-sdk-go-v2) instead of the end-of-support v1 SDK.

* Import path is now `github.com/JoshiiSinfield/go-helpers/v2/...`.
* `session` helpers return `aws.Config` instead of `client.ConfigProvider`; pass it to `CreateSTSClient` or any `<service>.NewFromConfig`.
* AWS calls take a `context.Context` as the first argument.
* Functions return an `error` instead of panicking or logging:
  `CreateSessionFromProfile`, `CreateSimpleSession`, `CreateS3Client`, `DownloadFromS3`,
  `GetAccountNumberFromSession`, `ReadS3EventFromFile`, `ReadSNSEventFromFile`.
* `CreateS3Client` returns `*s3.Client`; `CreateSTSClient` returns `*sts.Client`.
* `errors.ErrorCode(err)` returns the AWS API error code for an error.
