import type { Metadata } from "next";
import { EndpointEditor } from "@/components/endpoint-editor";

export const metadata: Metadata = { title: "新建 Mock API" };
export default function NewMockPage() { return <EndpointEditor />; }
