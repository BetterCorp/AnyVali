import { type } from "arktype";
const schema = type({
  shipping: {
    name: "2 <= string <= 60",
    city: "2 <= string <= 80",
    postcode: "4 <= string <= 12",
    "+": "delete",
  },
  items: type({
    sku: "string",
    quantity: "1 <= number.integer <= 2147483647",
    cents: "0 <= number.integer <= 9007199254740991",
    "+": "delete",
  }).array(),
  "+": "delete",
});
export function parse(x) {
  const data = schema(x);
  return data instanceof type.errors
    ? { success: false, issues: data }
    : { success: true, data };
}
