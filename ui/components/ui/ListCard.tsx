import type { ReactNode } from "react";
import AppCard from "./AppCard";
import CardHeader from "./CardHeader";
import InfoTooltip from "./InfoTooltip";

type Props = { title: string; description?: string; children: ReactNode };

export default function ListCard(props: Props) {
  return (
    <AppCard as="section" className="min-w-0" bodyClassName="min-w-0">
      <CardHeader
        title={props.title}
        titleExtras={
          props.description && (
            <InfoTooltip
              label={`About ${props.title}`}
              tip={props.description}
              icon="help"
            />
          )
        }
        className="mb-4"
      />
      {props.children}
    </AppCard>
  );
}
