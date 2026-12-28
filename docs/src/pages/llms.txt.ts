import { index } from "../llms";

export const GET = async () => new Response(await index());
