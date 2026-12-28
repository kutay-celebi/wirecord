import { full } from "../llms";

export const GET = async () => new Response(await full());
