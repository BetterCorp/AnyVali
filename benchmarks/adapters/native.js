import { object, string } from "anyvali";
export const schema = object({
  name: string().minLength(2).maxLength(60),
  city: string().minLength(2).maxLength(80),
  postcode: string().minLength(4).maxLength(12),
});
export const parse = (x) => schema.safeParse(x);
