"use client";

import { Plus, Trash2 } from "lucide-react";
import type { MatchCondition, MatchOperator } from "@/lib/mock-types";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { usePreferences } from "@/lib/preferences";

export function ConditionsEditor({ title, help, value, onChange, keyPlaceholder }: { title: string; help?: string; value: MatchCondition[]; onChange: (value: MatchCondition[]) => void; keyPlaceholder: string }) {
  const { t } = usePreferences();
  const operators: Array<{ value: MatchOperator; label: string }> = [
    { value: "equals", label: t("conditions.equals") },
    { value: "contains", label: t("conditions.contains") },
    { value: "regex", label: t("conditions.matchesRegex") },
    { value: "exists", label: t("conditions.exists") },
  ];
  function update(index: number, patch: Partial<MatchCondition>) { onChange(value.map((condition, i) => i === index ? { ...condition, ...patch } : condition)); }
  return <section className="space-y-2">
    <div className="flex items-center justify-between gap-2"><div><h3 className="text-sm font-medium">{title}</h3>{help && <p className="text-xs text-muted-foreground">{help}</p>}</div><Button type="button" variant="outline" size="sm" onClick={() => onChange([...value, { key: "", operator: "equals", value: "" }])}><Plus />{t("conditions.addCondition")}</Button></div>
    {value.length > 0 ? <div className="space-y-2">{value.map((condition, index) => <div key={index} className="grid gap-2 sm:grid-cols-[minmax(0,1.4fr)_150px_minmax(0,1fr)_36px]">
      <Input aria-label={`${title}${t("conditions.matchPath")}`} placeholder={keyPlaceholder} value={condition.key} onChange={(event) => update(index, { key: event.target.value })} />
      <Select value={condition.operator} onValueChange={(operator) => update(index, { operator: operator as MatchOperator })}><SelectTrigger aria-label={t("conditions.matchType")} className="w-full"><SelectValue /></SelectTrigger><SelectContent>{operators.map((item) => <SelectItem key={item.value} value={item.value}>{item.label}</SelectItem>)}</SelectContent></Select>
      <Input aria-label={t("conditions.matchValue")} placeholder={condition.operator === "regex" ? t("conditions.regularExpression") : t("conditions.matchValue")} disabled={condition.operator === "exists"} value={condition.value ?? ""} onChange={(event) => update(index, { value: event.target.value })} />
      <Button type="button" variant="ghost" size="icon" aria-label={t("conditions.removeCondition")} onClick={() => onChange(value.filter((_, i) => i !== index))}><Trash2 /></Button>
    </div>)}</div> : <p className="rounded-md border border-dashed p-3 text-sm text-muted-foreground">{t("conditions.emptyGroup")}</p>}
  </section>;
}
