// The package-secrets scenario's function: pushed to a fixture ECR
// repository as a single-layer zip artifact by the scenario's setup script,
// then staged and uploaded by the deploy.
exports.handler = async () => ({ statusCode: 200, body: "ok" });
