import { TopDeals, Hero, Quads, StoreInfo } from "../../components/store/Sections.jsx";
import Results from "../../components/store/Results.jsx";

export default function Home() {
  return <>
    <TopDeals />
    <Hero />
    <main className="wrap">
      <Quads />
      <Results />
      <StoreInfo />
    </main>
  </>;
}
