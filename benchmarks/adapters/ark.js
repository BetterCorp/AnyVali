import { type } from "arktype";
const schema = type({
  name: "2 <= string <= 60",
  city: "2 <= string <= 80",
  postcode: "4 <= string <= 12",
  "+": "delete",
});
export function parse(x) {
  const data = schema(x);
  return data instanceof type.errors
    ? { success: false, issues: data }
    : { success: true, data };
}
