import { TypeCompiler } from "@sinclair/typebox/compiler";
import schema from "./json.js";
const validator = TypeCompiler.Compile(schema);
export const parse = (x) => validator.Check(x);
