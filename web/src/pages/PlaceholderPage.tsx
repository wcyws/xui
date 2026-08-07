/**
 * Generic placeholder for reserved route slots (Wave 3-5 pages). The route is
 * reachable so the nav is consistent, but content is intentionally not
 * implemented in this milestone.
 */

import { PageHeader } from '../components';

export interface PlaceholderPageProps {
  title: string;
  /** Wave this page belongs to, e.g. "Wave 3". */
  wave?: string;
}

export function PlaceholderPage({ title, wave }: PlaceholderPageProps) {
  return (
    <div className="page">
      <PageHeader title={title} subtitle="Reserved route — content not implemented yet" />
      <p className="muted">
        {wave ? `${wave}: ` : ''}This page is an empty slot. It will be implemented in a later
        milestone.
      </p>
    </div>
  );
}
