# Text Embeddings

This preset deploys `text-embedding-3-large` with a pinned version -- the shape retrieval and RAG pipelines want: vectors stored today must stay comparable with vectors computed next month, so the model version never moves on its own.

## When to Use

- Embedding pipelines feeding a vector store or search index
- RAG applications where index and query embeddings must match
- Batch document processing

## Key Configuration Choices

- **Version pinned to `1`** -- embedding outputs differ across model versions, so the manifest owns the version
- **NO_AUTO_UPGRADE** -- an automatic upgrade would silently make old vectors incomparable with new ones. The deployment stops working when its version retires, so plan the re-index before that date
- **Standard SKU** -- regional per-token billing; raise `capacity` in place when indexing jobs need more throughput
- **Re-embed deliberately** -- when you DO change the version, plan the re-index; that is a data migration, not a config change

## Placeholders to Replace

| Placeholder | Description | Where to Find |
| --- | --- | --- |
| `<your-cognitive-account-id>` | ARM ID of the parent account (kind OpenAI or AIServices) | `AzureCognitiveAccount` status outputs (`cognitive_account_id`), or reference it with valueFrom |
