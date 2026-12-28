import { createApp, h, ref } from "vue";
import { connect, createVerifier } from "./validation.js";
import "./style.css";

async function start() {
  const parse =
    import.meta.env.MODE === "compiled"
      ? (await import("../address.generated.anyvali.json?validator")).safeParse
      : await connect();
  const status = ref("");
  createApp({
    setup() {
      const { edited, verify } = createVerifier((message) => {
        status.value = message;
      });
      function onSubmit(e) {
        e.preventDefault();
        verify(e.currentTarget, parse);
      }
      return () =>
        h("form", { onSubmit, onInput: edited }, [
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
