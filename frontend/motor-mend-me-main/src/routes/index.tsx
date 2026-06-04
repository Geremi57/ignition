import { createFileRoute, Link } from "@tanstack/react-router";
import { Button } from "@/components/ui/button";

export const Route = createFileRoute("/")({
  head: () => ({
    meta: [
      { title: "Start My Car — Fix It Yourself" },
      { name: "description", content: "Search your car make and problem. Get video guides and manuals to fix your car." },
      { property: "og:title", content: "Start My Car — Fix It Yourself" },
      { property: "og:description", content: "Search your car make and problem. Get video guides and manuals to fix your car." },
    ],
  }),
  component: Index,
});

function Index() {
  return (
    <div className="flex min-h-screen flex-col">
      <header className="flex items-center justify-between px-6 py-5 md:px-10">
        <span className="text-lg font-bold tracking-tight text-foreground">
          Start My Car
        </span>
        <div className="flex items-center gap-3">
          <Link to="/login">
            <Button variant="ghost" size="sm">
              Sign in
            </Button>
          </Link>
          <Link to="/register">
            <Button size="sm" className="font-semibold">
              Get started
            </Button>
          </Link>
        </div>
      </header>

      <main className="flex flex-1 flex-col items-center justify-center px-6 text-center">
        <h1 className="max-w-md text-4xl font-bold leading-tight tracking-tight text-foreground md:max-w-lg md:text-5xl">
          Diagnose &amp; fix your car
        </h1>
        <p className="mt-4 max-w-sm text-base text-muted-foreground md:max-w-md md:text-lg">
          Search by make and problem. Access video guides and repair manuals — subscribe or pay per guide.
        </p>
        <div className="mt-8 flex flex-col gap-3 sm:flex-row">
          <Link to="/register">
            <Button size="lg" className="h-12 px-8 text-base font-semibold">
              Get started
            </Button>
          </Link>
          <Link to="/login">
            <Button
              variant="outline"
              size="lg"
              className="h-12 px-8 text-base font-semibold"
            >
              Sign in
            </Button>
          </Link>
        </div>
      </main>

      <footer className="px-6 py-6 text-center text-xs text-muted-foreground md:px-10">
        Start My Car. Built for DIY mechanics.
      </footer>
    </div>
  );
}
