import Ajv from "ajv";
import schema from "./json.js";
const validate = new Ajv().compile(schema);
export const parse = (x) => validate(x);
