"use client";
import { useState, useEffect } from "react";
import { connect, submit } from "../../web/validation.js";

export default function Page() {
  const [parse, setParse] = useState(null);
  const [status, setStatus] = useState("");
  useEffect(() => {
    connect()
      .then((fn) => setParse(() => fn))
      .catch(() => setStatus("Address validation is unavailable."));
  }, []);
  async function verify(e) {
    e.preventDefault();
    try {
      setStatus(await submit(e.currentTarget, parse));
    } catch {
      setStatus("Unable to verify. Please retry.");
    }
  }
  return (
    <form onSubmit={verify}>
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
