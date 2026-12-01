import { redirect } from "next/navigation";
import { parseDiscountCodeParam } from "@/lib/discount-code";

type Props = {
  searchParams: Promise<{ code?: string | string[] }>;
};

export default async function PricingPage({ searchParams }: Props) {
  const params = await searchParams;
  const raw = Array.isArray(params.code) ? params.code[0] : params.code;
  const code = parseDiscountCodeParam(raw);
  const target = code
    ? `/app/settings/billing?code=${encodeURIComponent(code)}`
    : "/app/settings/billing";
  redirect(target);
}
