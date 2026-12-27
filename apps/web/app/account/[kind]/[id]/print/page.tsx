import DocumentPrint from "./view";
export default async function PrintPage({
  params,
}: {
  params: Promise<{ kind: string; id: string }>;
}) {
  const { kind, id } = await params;
  return <DocumentPrint kind={kind} id={id} />;
}
