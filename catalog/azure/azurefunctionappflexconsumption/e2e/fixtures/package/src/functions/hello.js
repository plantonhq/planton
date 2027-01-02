// The package scenario's one function: an anonymous HTTP trigger the lane
// finds registered through ARM after the deploy.
const { app } = require('@azure/functions');

app.http('hello', {
  methods: ['GET'],
  authLevel: 'anonymous',
  handler: async () => ({ body: 'hello from a staged package' }),
});
