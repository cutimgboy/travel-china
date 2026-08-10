import { Badge, Button, Card, CardContent, CardFooter } from "@travel-china/ui";
import Image from "next/image";
import Link from "next/link";

export interface CitySummary {
  id: string;
  slug: string;
  name: string;
  province: string;
  summary: string;
  imageSrc: string;
  tag: string;
}

export type CityListState =
  | { kind: "loading" }
  | { kind: "empty" }
  | { kind: "error"; message: string }
  | { kind: "ready"; cities: readonly CitySummary[] };

export interface CityListProps {
  state: CityListState;
}

export function CityList({ state }: CityListProps) {
  if (state.kind === "loading") {
    return (
      <section aria-label="城市列表" aria-busy="true" role="status">
        <p>城市加载中</p>
      </section>
    );
  }

  if (state.kind === "empty") {
    return (
      <section className="py-20 text-center">
        <h1 className="text-text-primary text-3xl font-semibold">
          暂未找到城市
        </h1>
        <p className="text-text-secondary mt-3">
          我们正在准备更多值得慢慢探索的目的地。
        </p>
        <Link
          className="rounded-control border-border bg-surface text-text hover:bg-surface/80 mt-6 inline-flex h-[var(--control-height-md)] items-center justify-center border px-[var(--control-padding-x-md)] text-sm font-medium transition-colors focus-visible:ring-2 focus-visible:ring-[var(--color-focus-ring)] focus-visible:ring-offset-2 focus-visible:outline-none"
          href="/"
        >
          查看旅行灵感
        </Link>
      </section>
    );
  }

  if (state.kind === "error") {
    return (
      <section className="py-20 text-center">
        <div role="alert">
          <h1 className="text-text-primary text-3xl font-semibold">
            暂时无法加载城市
          </h1>
          <p className="text-text-secondary mt-3">{state.message}</p>
        </div>
        <form action="/zh-CN/cities" className="mt-6" method="get">
          <Button type="submit">重试</Button>
        </form>
      </section>
    );
  }

  return (
    <section aria-labelledby="cities-heading">
      <div className="max-w-2xl">
        <p className="text-action-primary text-sm font-medium">目的地</p>
        <h1
          className="text-text-primary mt-3 text-4xl font-semibold tracking-tight sm:text-5xl"
          id="cities-heading"
        >
          从一座城市开始认识中国
        </h1>
        <p className="text-text-secondary mt-4 text-lg leading-8">
          以城市为线索，慢慢走进风景、日常与地方风味。
        </p>
      </div>
      <div className="mt-10 grid gap-6 md:grid-cols-2 xl:grid-cols-3">
        {state.cities.map((city, index) => (
          <article className="group overflow-hidden" key={city.id}>
            <Card className="h-full overflow-hidden">
              <Image
                alt={`${city.name}${city.province}城市风景`}
                className="aspect-[4/3] w-full object-cover transition-transform duration-300 group-hover:scale-[1.02]"
                height={1200}
                {...(index === 0
                  ? { preload: true }
                  : { loading: "lazy" as const })}
                sizes="(min-width: 1280px) 33vw, (min-width: 768px) 50vw, 100vw"
                src={city.imageSrc}
                width={1600}
              />
              <CardContent className="space-y-4">
                <Badge variant="brand">{city.tag}</Badge>
                <div>
                  <p className="text-text-secondary text-sm">{city.province}</p>
                  <h2 className="text-text-primary mt-1 text-2xl font-semibold">
                    {city.name}
                  </h2>
                </div>
                <p className="text-text-secondary leading-7">{city.summary}</p>
              </CardContent>
              <CardFooter>
                <a
                  className="rounded-control text-text hover:bg-surface inline-flex h-[var(--control-height-md)] items-center justify-center px-[var(--control-padding-x-md)] text-sm font-medium transition-colors focus-visible:ring-2 focus-visible:ring-[var(--color-focus-ring)] focus-visible:ring-offset-2 focus-visible:outline-none"
                  href={`/zh-CN/cities/${city.slug}`}
                >
                  探索{city.name}
                </a>
              </CardFooter>
            </Card>
          </article>
        ))}
      </div>
    </section>
  );
}
