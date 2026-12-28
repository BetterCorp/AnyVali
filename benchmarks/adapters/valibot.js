import * as v from "valibot";
const field = (min, max) =>
  v.pipe(v.string(), v.minLength(min), v.maxLength(max));
const schema = v.object({
  name: field(2, 60),
  city: field(2, 80),
  postcode: field(4, 12),
});
export function parse(x) {
  const r = v.safeParse(schema, x);
  return r.success ? { success: true, data: r.output } : r;
}
