import { CategoriesSection } from './categories-section'
import { HeroSection } from './hero-section'
import { HowItWorksSection } from './how-it-works-section'
import { LatestListingsSection } from './latest-listings-section'
import { LostFoundSection } from './lost-found-section'

export function HomePage() {
  return (
    <>
      <HeroSection />
      <LostFoundSection />
      <HowItWorksSection />
      <CategoriesSection />
      <LatestListingsSection />
    </>
  )
}
