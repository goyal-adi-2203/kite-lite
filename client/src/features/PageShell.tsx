import type { ReactNode } from "react";

type PageShellProps = {
    title: string
    description?: string
    children?: ReactNode
};

export default function PageShell({
    title, description, children
}: PageShellProps) {
  return (
    <section className="p-4 md:p-6">
        <h1 className="text-xl font-semibold">{title}</h1>
        {description && <p className="mt-1">{description}</p>}
        {children}
    </section>
  );
};
