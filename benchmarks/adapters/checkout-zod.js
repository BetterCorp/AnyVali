import * as z from "zod";
const schema = z.object({
  shipping: z.object({
    name: z.string().min(2).max(60),
    city: z.string().min(2).max(80),
    postcode: z.string().min(4).max(12),
  }),
  items: z.array(
    z.object({
      sku: z.string(),
      quantity: z.int32().min(1),
      cents: z.int().min(0),
    }),
  ),
});
export const parse = (x) => schema.safeParse(x);
