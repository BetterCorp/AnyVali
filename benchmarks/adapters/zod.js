import * as z from "zod";
const schema = z.object({
  name: z.string().min(2).max(60),
  city: z.string().min(2).max(80),
  postcode: z.string().min(4).max(12),
});
export const parse = (x) => schema.safeParse(x);
