import { importSchema } from "anyvali";
import doc from "../address.generated.anyvali.json" with { type: "json" };
const schema = importSchema(doc);
export const parse = (x) => schema.safeParse(x);
