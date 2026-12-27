import Storefront from "../../../storefront";
export default async function SalePage({
  params,
}: {
  params: Promise<{ slug: string; path?: string[] }>;
}) {
  const { slug, path } = await params;
  return <Storefront slug={slug} path={path || []} />;
}
