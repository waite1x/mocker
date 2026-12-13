"use client";

import { AddRegular as Plus, DeleteRegular as Trash2 } from "@fluentui/react-icons";
import type { MatchCondition, MatchOperator } from "@/lib/mock-types";
import { Button, Card } from "@fluentui/react-components";
import { Input } from "@fluentui/react-components";
import { Dropdown, Option } from "@fluentui/react-components";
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
    <div className="flex items-center justify-between gap-2"><div><h3 className="text-sm font-medium">{title}</h3>{help && <p className="text-xs ">{help}</p>}</div><Button type="button" appearance="outline" size="small" onClick={() => onChange([...value, { key: "", operator: "equals", value: "" }])}><Plus />{t("conditions.addCondition")}</Button></div>
    {value.length > 0 ? <div className="space-y-2">{value.map((condition, index) => <div key={index} className="grid gap-2 sm:grid-cols-[minmax(0,1.4fr)_minmax(7rem,0.7fr)_minmax(0,1fr)_36px]">
      <Input className="w-full min-w-0" aria-label={`${title}${t("conditions.matchPath")}`} placeholder={keyPlaceholder} value={condition.key} onChange={(event) => update(index, { key: event.target.value })} />
      <Dropdown className="w-full" selectedOptions={[condition.operator]} value={operators.find((item) => item.value === condition.operator)?.label ?? ""} onOptionSelect={(_, data) => { if (data.optionValue) update(index, { operator: data.optionValue as MatchOperator }); }} listbox={{ style: { maxHeight: "min(20rem, 40vh)", overflowY: "auto" } }}>{operators.map((item) => <Option key={item.value} value={item.value} text={item.label}>{item.label}</Option>)}</Dropdown>
      <Input className="w-full min-w-0" aria-label={t("conditions.matchValue")} placeholder={condition.operator === "regex" ? t("conditions.regularExpression") : t("conditions.matchValue")} disabled={condition.operator === "exists"} value={condition.value ?? ""} onChange={(event) => update(index, { value: event.target.value })} />
      <Button type="button" appearance="subtle" size="medium" aria-label={t("conditions.removeCondition")} onClick={() => onChange(value.filter((_, i) => i !== index))}><Trash2 /></Button>
    </div>)}</div> : <Card><p className="p-3 text-sm">{t("conditions.emptyGroup")}</p></Card>}
  </section>;
}


