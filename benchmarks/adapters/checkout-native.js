import { object, string, int32, int64, array } from "anyvali";
import { schema as shipping } from "./native.js";
export const schema = object({
  shipping,
  items: array(
    object({ sku: string(), quantity: int32().min(1), cents: int64().min(0) }),
  ),
});
export const parse = (x) => schema.safeParse(x);
