import type { ReactNode } from "react";
import AppCard from "./AppCard";
import CardHeader from "./CardHeader";

type Props = { title: string; description?: string; children: ReactNode };

export default function ListCard(props: Props) {
  return (
    <AppCard as="section" className="min-w-0" bodyClassName="min-w-0">
      <CardHeader
        title={props.title}
        description={props.description}
        className="mb-4"
      />
      {props.children}
    </AppCard>
  );
}
