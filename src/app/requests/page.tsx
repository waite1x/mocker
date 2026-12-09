import type { Metadata } from "next";
import { RequestsPage } from "@/components/requests-page";

export const metadata: Metadata = { title: "请求记录" };
export default function Page() { return <RequestsPage />; }
