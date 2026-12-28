// Pure JSON, no SDK imports. Rotate object shapes, values, failure position
// and collection size, keeping the same sequence for all adapters.
export const addresses = Array.from({ length: 128 }, (_, i) => {
  const name = "User " + i,
    city = i % 2 ? "Durban" : "Cape Town",
    postcode = String(4000 + i);
  const good =
    i % 2
      ? { name, city, postcode, extra: i }
      : { city, postcode, name, extra: i };
  const bad = { ...good };
  switch (i % 4) {
    case 0:
      bad.name = "";
      break;
    case 1:
      bad.city = 5;
      break;
    case 2:
      delete bad.postcode;
      break;
    case 3:
      bad.postcode = "X";
      bad.name = "";
      break;
  }
  return [good, bad];
});
export const checkouts = addresses.map(([shipping], i) => {
  const items = Array.from({ length: 10 + (i % 21) }, (_, j) => ({
    sku: "SKU-" + i + "-" + j,
    quantity: 1 + (j % 4),
    cents: 1000 + i + j,
    internal: true,
  }));
  const good = { shipping, items, id: i },
    bad = structuredClone(good);
  bad.items[i % items.length].quantity = 0;
  return [good, bad];
});
