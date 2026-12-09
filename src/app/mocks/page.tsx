import type { Metadata } from "next";
import { MocksList } from "@/components/mocks-list";

export const metadata: Metadata = { title: "Mock API" };
export default function MocksPage() { return <MocksList />; }
