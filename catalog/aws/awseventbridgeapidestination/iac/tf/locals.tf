locals {
  # Resource-identity tags match the Pulumi module key-for-key. NOTE:
  # neither aws_cloudwatch_event_connection nor
  # aws_cloudwatch_event_api_destination is taggable at AWS - the
  # deliberate tag-convention absence (the AwsCloudwatchDashboard
  # precedent). Kept for the day AWS adds tagging.
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsEventBridgeApiDestination"
    "planton.dev/id"   = var.metadata.id
  }
}
