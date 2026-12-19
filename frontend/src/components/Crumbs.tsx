import { Fragment } from 'react'
import { Link } from 'react-router-dom'
import { Breadcrumb, BreadcrumbItem, BreadcrumbList, BreadcrumbPage, BreadcrumbSeparator } from '@/components/ui/breadcrumb'

export type Crumb = { label: string; to?: string }

export function Crumbs({ items, dark }: { items: Crumb[]; dark?: boolean }) {
  return (
    <Breadcrumb>
      <BreadcrumbList className={dark ? 'text-nav-muted' : undefined}>
        {items.map((c, i) => (
          <Fragment key={i}>
            {i > 0 && <BreadcrumbSeparator>/</BreadcrumbSeparator>}
            <BreadcrumbItem>
              {c.to ? (
                <Link to={c.to} className={dark ? 'hover:text-white' : 'hover:text-foreground'}>{c.label}</Link>
              ) : (
                <BreadcrumbPage className={dark ? 'text-white' : undefined}>{c.label}</BreadcrumbPage>
              )}
            </BreadcrumbItem>
          </Fragment>
        ))}
      </BreadcrumbList>
    </Breadcrumb>
  )
}
