import { importSchema } from "anyvali";

export async function connect() {
  const response = await fetch("/address");
  if (!response.ok) throw Error("Schema unavailable");
  const schema = importSchema(await response.json());
  return (input) => schema.safeParse(input);
}

async function submit(form, parse) {
  const input = Object.fromEntries(new FormData(form));
  const result = parse(input);
  if (!result.success)
    return result.issues
      .map((i) => i.path.join(".") + " — " + i.message)
      .join("\n");
  const response = await fetch("/address", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(result.data),
  });
  return response.ok && (await response.json()).success
    ? "Address verified"
    : "Server rejected address";
}

// A changed field or a newer submission supersedes any pending response.
export function createVerifier(setStatus) {
  let revision = 0;
  return {
    edited() {
      revision++;
      setStatus("");
    },
    async verify(form, parse) {
      const current = ++revision;
      setStatus("Checking…");
      const message = await submit(form, parse).catch(
        () => "Unable to verify. Please retry.",
      );
      if (current === revision) setStatus(message);
    },
  };
}
