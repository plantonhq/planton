# Makes the ARN and revision outputs name the revision an edit just registered.
#
# The provider predicts whether an edit registers a new revision, and often
# predicts wrongly: any edit to a job on EKS, and most edits beside a retry
# strategy. The plan then holds the old ARN as a known value, and OpenTofu does
# not read an output again after apply when its planned value was known, so the
# output would name the retired revision until the next deploy.
#
# This lookup waits for the job definition, so any change to it leaves
# arn_prefix unknown until apply, and an output gated on it is read again then.
# The value still comes from the resource: the lookup's own arn is an input,
# and is empty while the read is waiting. On a plan with no changes the lookup
# is read at once and nothing shows.
data "aws_batch_job_definition" "registered" {
  arn        = aws_batch_job_definition.this.arn
  depends_on = [aws_batch_job_definition.this]
}

locals {
  registered_arn = data.aws_batch_job_definition.registered.arn_prefix == null ? null : aws_batch_job_definition.this.arn
}
