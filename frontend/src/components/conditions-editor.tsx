import { ActionIcon, Block } from "@lobehub/ui";
import { Button } from "@lobehub/ui";
import { SingleSelect as Select } from "@/components/single-select";
import { Input as TextInput } from "@lobehub/ui";

import { Plus, Trash2 } from "lucide-react";
import type { MatchCondition, MatchOperator } from "@/lib/mock-types";
import { usePreferences } from "@/lib/preferences";

export function ConditionsEditor({
  title,
  help,
  value,
  onChange,
  keyPlaceholder,
}: {
  title: string;
  help?: string;
  value: MatchCondition[];
  onChange: (value: MatchCondition[]) => void;
  keyPlaceholder: string;
}) {
  const { t } = usePreferences();
  const operators: Array<{ value: MatchOperator; label: string }> = [
    { value: "equals", label: t("conditions.equals") },
    { value: "contains", label: t("conditions.contains") },
    { value: "regex", label: t("conditions.matchesRegex") },
    { value: "exists", label: t("conditions.exists") },
  ];
  function update(index: number, patch: Partial<MatchCondition>) {
    onChange(value.map((condition, i) => (i === index ? { ...condition, ...patch } : condition)));
  }
  return (
    <section className="space-y-2">
      <div className="flex items-center justify-between gap-2">
        <div>
          <h3 className="text-sm font-medium">{title}</h3>
          {help && <p className="text-xs ">{help}</p>}
        </div>
        <Button
          htmlType="button"
          variant="outline"
          size="small"
          onClick={() => onChange([...value, { key: "", operator: "equals", value: "" }])}
        >
          <Plus size={16} />
          {t("conditions.addCondition")}
        </Button>
      </div>
      {value.length > 0 ? (
        <div className="space-y-2">
          {value.map((condition, index) => (
            <div
              key={index}
              className="grid gap-2 sm:grid-cols-[minmax(0,1.4fr)_minmax(7rem,0.7fr)_minmax(0,1fr)_36px]"
            >
              <TextInput
                className="w-full min-w-0"
                aria-label={`${title}${t("conditions.matchPath")}`}
                placeholder={keyPlaceholder}
                value={condition.key}
                onChange={(event) => update(index, { key: event.target.value })}
              />
              <Select
                className="w-full"
                value={condition.operator}
                onChange={(optionValue) => {
                  if (optionValue) update(index, { operator: optionValue as MatchOperator });
                }}
                options={operators}
              />
              <TextInput
                className="w-full min-w-0"
                aria-label={t("conditions.matchValue")}
                placeholder={
                  condition.operator === "regex"
                    ? t("conditions.regularExpression")
                    : t("conditions.matchValue")
                }
                disabled={condition.operator === "exists"}
                value={condition.value ?? ""}
                onChange={(event) => update(index, { value: event.target.value })}
              />
              <ActionIcon
                size="middle"
                aria-label={t("conditions.removeCondition")}
                onClick={() => onChange(value.filter((_, i) => i !== index))}
                icon={<Trash2 size={16} />}
              />
            </div>
          ))}
        </div>
      ) : (
        <Block padding={16} variant="outlined">
          <p className="p-3 text-sm">{t("conditions.emptyGroup")}</p>
        </Block>
      )}
    </section>
  );
}
