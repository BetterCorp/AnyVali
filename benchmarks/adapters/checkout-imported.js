import { importSchema } from "anyvali";
import doc from "../checkout.generated.anyvali.json" with { type: "json" };
const schema = importSchema(doc);
export const parse = (x) => schema.safeParse(x);
