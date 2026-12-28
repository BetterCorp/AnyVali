import { createApp, h, ref } from "vue";
import { connect, submit } from "./validation.js";
import "./style.css";

async function start() {
  const parse =
    import.meta.env.MODE === "compiled"
      ? (await import("../address.generated.anyvali.json?validator")).safeParse
      : await connect();
  const status = ref("");
  createApp({
    setup() {
      async function verify(e) {
        e.preventDefault();
        try {
          status.value = await submit(e.currentTarget, parse);
        } catch {
          status.value = "Unable to verify. Please retry.";
        }
      }
      return () =>
        h("form", { onSubmit: verify }, [
          h("small", "ANYVALI / VUE + PHP"),
          h("h1", "Delivery address"),
          ...Object.entries({
            name: "Full name",
            city: "City",
            postcode: "Postal code",
          }).map(([name, label]) => h("label", [label, h("input", { name })])),
          h("button", "Verify address"),
          h("output", status.value),
        ]);
    },
  }).mount("#app");
}
start().catch(() => {
  document.querySelector("#app").textContent =
    "Address validation is unavailable.";
});
