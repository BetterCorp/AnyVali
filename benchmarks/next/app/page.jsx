"use client";
import { useState, useEffect, useMemo } from "react";
import { connect, createVerifier } from "../../web/validation.js";

export default function Page() {
  const [parse, setParse] = useState(null);
  const [status, setStatus] = useState("");
  useEffect(() => {
    connect()
      .then((fn) => setParse(() => fn))
      .catch(() => setStatus("Address validation is unavailable."));
  }, []);
  const { edited, verify } = useMemo(() => createVerifier(setStatus), []);
  function onSubmit(e) {
    e.preventDefault();
    if (parse) verify(e.currentTarget, parse);
  }
  return (
    <form onSubmit={onSubmit} onInput={parse ? edited : undefined}>
      <small>ANYVALI / NEXT.JS + PHP</small>
      <h1>Delivery address</h1>
      <label>
        Full name
        <input name="name" />
      </label>
      <label>
        City
        <input name="city" />
      </label>
      <label>
        Postal code
        <input name="postcode" />
      </label>
      <button disabled={!parse}>Verify address</button>
      <output>{status}</output>
    </form>
  );
}
