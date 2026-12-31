import { useMutation, useQuery } from "@tanstack/react-query";
import { useEffect } from "react";
import { useParams, useSearchParams } from "react-router";
import { ApiError, api, type Submission } from "../api/client";
import { visitorTools } from "../agent-tools";
import { FormView } from "../form-view";
import { LoadError } from "../ui";
import { useTools } from "../webmcp";

export function PublicFormPage() {
  const { slug = "" } = useParams();
  const [params] = useSearchParams();
  const campaign = (params.get("campaign") ?? params.get("utm_campaign") ?? "").slice(0, 200);
  const form = useQuery({
    queryKey: ["public-form", slug],
    queryFn: () => api.publicForm(slug),
    // Each request counts as a view, so ask once per visit.
    staleTime: Infinity,
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
  });
  const submit = useMutation({ mutationFn: (values: Submission) => api.submit(slug, { ...values, campaign }) });

  // Sending through the mutation makes the page show the result to the visitor.
  useTools(form.data ? slug : "", form.data ? visitorTools(form.data, submit.mutateAsync) : []);

  useEffect(() => {
    if (form.data) document.title = form.data.headline;
  }, [form.data]);

  return (
    <main className="public">
      {form.error instanceof ApiError && form.error.status === 404 ? (
        <div className="public-form">
          <h1>This form is closed</h1>
          <p>Ask the person who sent you the link for a new one.</p>
        </div>
      ) : (
        form.error && <LoadError error={form.error} retry={() => form.refetch()} />
      )}
      {form.data &&
        (submit.isSuccess ? (
          <div className="public-form" role="status">
            <h1>{form.data.thanks}</h1>
            {form.data.services.length > 0 && (
              <button type="button" onClick={() => submit.reset()}>
                Request something else
              </button>
            )}
          </div>
        ) : (
          <FormView form={form.data} service={params.get("service") ?? ""} pending={submit.isPending} error={submit.error?.message} onSubmit={(v) => submit.mutate(v)} />
        ))}
    </main>
  );
}
