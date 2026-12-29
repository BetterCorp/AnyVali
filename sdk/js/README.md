# AnyVali for JavaScript and TypeScript

Define validators in JavaScript or import portable AnyVali documents produced by another SDK.

```sh
npm install anyvali
```

```ts
import { object, string, exportSchema, importSchema } from "anyvali";

const address = object({
  name: string().minLength(2),
  city: string().minLength(2),
  postcode: string().minLength(4),
});

const document = exportSchema(address);
const validator = importSchema(document);
const result = validator.safeParse({ name: "Test User", city: "Durban", postcode: "4001" });
if (result.success) console.log(result.data);
else console.log(result.issues);
```

The ESM package includes TypeScript declarations. Import DOM helpers from
`anyvali/forms`. When sharing schemas with browsers, expose only public
validation rules and validate incoming requests again on the server.

[JavaScript SDK guide](https://github.com/BetterCorp/AnyVali/blob/master/docs/sdk-js.md) · [Framework examples](https://github.com/BetterCorp/AnyVali/tree/1b17746cf1a0ca643e00659c064c9705b488f732/benchmarks) · [Project documentation](https://docs.anyvali.com)

MIT licensed.
