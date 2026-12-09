# Real wrangler upload forms

What `wrangler deploy --dry-run --outfile` wrote, with wrangler 4.171.1, for four small projects. The bundle task's parser is tested against these bytes, so it reads what wrangler really writes; the other cases build their forms with the same machinery wrangler uses (undici's `FormData` and `Response`).

| Form | The project |
|---|---|
| `modules.form` | `main = "src/index.js"`, `upload_source_maps = true`, `find_additional_modules = true`, `rules` typing `**/*.dat` as Data and `lib/**/*.js` as ESModule; it imports `./add.wasm`, `./page.html`, `./blob.dat` and `import("./lib/extra.js")`. Parts: `index.js`, `add.wasm` (application/wasm), `blob.dat` (application/octet-stream), `lib/extra.js` (application/javascript+module), `page.html` (text/plain), `index.js.map` (application/source-map). |
| `assets-only.form` | no `main`, `[assets] directory = "./public"`. Wrangler uploads its own `no-op-worker.js` as the main module. |
| `empty-text-module.form` | `main = "src/index.js"`, importing an empty `./empty.txt`. Without `find_additional_modules`, wrangler names the part `./<sha1>-empty.txt`. |
| `service-worker.form` | `main = "src/index.js"` with `addEventListener("fetch", ...)`. The metadata carries `body_part`, and the part is `application/javascript`. |
