module Test.OpticsProfunctor2000 (prepare) where

import Prelude

import Bench as Bench
import Bench.Profunctor
  ( class Choice
  , class Strong
  , class Wander
  , AdditiveInt(..)
  , First(..)
  , Forget(..)
  , Star(..)
  , dimap
  , first
  , right
  , wander
  )
import Data.Array as Array
import Data.Either (Either(..), either)
import Data.Maybe (Maybe(..))
import Data.Symbol (class IsSymbol)
import Data.Traversable (class Traversable, traverse)
import Data.Tuple (Tuple(..))
import Effect (Effect)
import Prim.Row as Row
import Record as Record
import Type.Proxy (Proxy(..))

-- Profunctor optics benchmark (mirrors purescript-profunctor-lenses):
-- higher-rank Lens / Prism / AffineTraversal / Traversal composed via (<<<)
-- over nested records, sum types, and array traversals (view, preview, set,
-- over, foldMapOf, traverseOf).

type Optic p s t a b = p a b -> p s t
type Lens s t a b = forall p. Strong p => Optic p s t a b
type Prism s t a b = forall p. Choice p => Optic p s t a b
type AffineTraversal s t a b = forall p. Strong p => Choice p => Optic p s t a b
type Traversal s t a b = forall p. Wander p => Optic p s t a b

lens :: forall s t a b. (s -> a) -> (s -> b -> t) -> Lens s t a b
lens getFn setFn = dimap (\s -> Tuple (getFn s) s) (\(Tuple b s) -> setFn s b) <<< first

prop
  :: forall l r1 r2 r a b
   . IsSymbol l
  => Row.Cons l a r r1
  => Row.Cons l b r r2
  => Proxy l
  -> Lens (Record r1) (Record r2) a b
prop l = lens (Record.get l) (\r b -> Record.set l b r)

prism :: forall s t a b. (b -> t) -> (s -> Either t a) -> Prism s t a b
prism reviewFn matchFn = dimap matchFn (either identity reviewFn) <<< right

_Just :: forall a b. Prism (Maybe a) (Maybe b) a b
_Just = prism Just (case _ of
  Just a -> Right a
  Nothing -> Left Nothing)

_Right :: forall e a b. Prism (Either e a) (Either e b) a b
_Right = prism Right (case _ of
  Right a -> Right a
  Left e -> Left (Left e))

traversed :: forall t a b. Traversable t => Traversal (t a) (t b) a b
traversed = wander traverse

view :: forall s t a b. Optic (Forget a) s t a b -> s -> a
view l s = case l (Forget identity) of
  Forget f -> f s

preview :: forall s t a b. Optic (Forget (First a)) s t a b -> s -> Maybe a
preview l s = case l (Forget (First <<< Just)) of
  Forget f -> case f s of
    First m -> m

foldMapOf :: forall r s t a b. Optic (Forget r) s t a b -> (a -> r) -> s -> r
foldMapOf l f s = case l (Forget f) of
  Forget g -> g s

over :: forall s t a b. Optic (->) s t a b -> (a -> b) -> s -> t
over l = l

set :: forall s t a b. Optic (->) s t a b -> b -> s -> t
set l b = over l (const b)

traverseOf :: forall f s t a b. Optic (Star f) s t a b -> (a -> f b) -> s -> f t
traverseOf l f = case l (Star f) of
  Star g -> g

data Discount
  = NoDiscount
  | Flat Int
  | Percent Int

type Price =
  { base :: Int
  , tax :: Int
  , discount :: Maybe Discount
  }

type LineItem =
  { sku :: Int
  , qty :: Int
  , price :: Price
  }

type Order =
  { id :: Int
  , meta :: { region :: Int, priority :: Int }
  , primary :: Either Int LineItem
  , items :: Array LineItem
  }

_meta :: forall r a b. Lens { meta :: a | r } { meta :: b | r } a b
_meta = prop (Proxy :: Proxy "meta")

_priority :: forall r a b. Lens { priority :: a | r } { priority :: b | r } a b
_priority = prop (Proxy :: Proxy "priority")

_region :: forall r a b. Lens { region :: a | r } { region :: b | r } a b
_region = prop (Proxy :: Proxy "region")

_primary :: forall r a b. Lens { primary :: a | r } { primary :: b | r } a b
_primary = prop (Proxy :: Proxy "primary")

_items :: forall r a b. Lens { items :: a | r } { items :: b | r } a b
_items = prop (Proxy :: Proxy "items")

_price :: forall r a b. Lens { price :: a | r } { price :: b | r } a b
_price = prop (Proxy :: Proxy "price")

_base :: forall r a b. Lens { base :: a | r } { base :: b | r } a b
_base = prop (Proxy :: Proxy "base")

_tax :: forall r a b. Lens { tax :: a | r } { tax :: b | r } a b
_tax = prop (Proxy :: Proxy "tax")

_qty :: forall r a b. Lens { qty :: a | r } { qty :: b | r } a b
_qty = prop (Proxy :: Proxy "qty")

_discount :: forall r a b. Lens { discount :: a | r } { discount :: b | r } a b
_discount = prop (Proxy :: Proxy "discount")

_Flat :: Prism Discount Discount Int Int
_Flat = prism Flat (case _ of
  Flat v -> Right v
  other -> Left other)

orderPriority :: Lens Order Order Int Int
orderPriority = _meta <<< _priority

orderRegion :: Lens Order Order Int Int
orderRegion = _meta <<< _region

primaryBase :: AffineTraversal Order Order Int Int
primaryBase = _primary <<< _Right <<< _price <<< _base

primaryFlatDiscount :: AffineTraversal Order Order Int Int
primaryFlatDiscount = _primary <<< _Right <<< _price <<< _discount <<< _Just <<< _Flat

allItemBases :: Traversal Order Order Int Int
allItemBases = _items <<< traversed <<< _price <<< _base

allItemTaxes :: Traversal Order Order Int Int
allItemTaxes = _items <<< traversed <<< _price <<< _tax

allItemQtys :: Traversal Order Order Int Int
allItemQtys = _items <<< traversed <<< _qty

mkInitialOrder :: Int -> Order
mkInitialOrder count =
  let
    mkItem i =
      { sku: 100 + i
      , qty: mod i 5 + 1
      , price:
          { base: 50 + i * 17
          , tax: mod (i * 7 + 3) 41
          , discount:
              if mod i 3 == 0 then Just (Flat (10 + i))
              else if mod i 3 == 1 then Just (Percent (5 + i))
              else Nothing
          }
      }
  in
    { id: 42
    , meta: { region: 7, priority: 3 }
    , primary: Right (mkItem 0)
    , items: Array.mapWithIndex (\i _ -> mkItem (i + 1)) (Array.replicate count 0)
    }

loop :: Int -> Int -> Order -> Int -> Int
loop i n order acc
  | i >= n = acc
  | otherwise =
      let
        o1 = over orderPriority (\p -> mod (p + i * 3 + 1) 1009) order
        o2 = set orderRegion (mod (view orderPriority o1 + i) 97) o1
        o3 = over primaryBase (\b -> mod (b + view orderRegion o2 + 7) 1000003) o2
        o4 = over primaryFlatDiscount (\d -> mod (d + 5) 251) o3
        flatVal = case preview primaryFlatDiscount o4 of
          Just v -> v
          Nothing -> 0
        o5 = over allItemBases (\b -> mod (b + flatVal + 1) 1000003) o4
        o6 = case traverseOf allItemTaxes (\t -> if mod i 16 == 15 && mod t 5 == 0 then Nothing else Just (mod (t + 1) 503)) o5 of
          Just updated -> updated
          Nothing -> o5
        AdditiveInt baseSum = foldMapOf allItemBases AdditiveInt o6
        AdditiveInt qtySum = foldMapOf allItemQtys AdditiveInt o6
        pBase = case preview primaryBase o6 of
          Just v -> v
          Nothing -> 0
        prio = view orderPriority o6
        acc' = mod (acc + baseSum + qtySum * 3 + pBase + prio + flatVal) 1000003
      in
        loop (i + 1) n o6 acc'

prepare :: Effect (Effect Int)
prepare = do
  n0 <- Bench.opaque 2000
  ord0 <- Bench.opaque (mkInitialOrder 6)
  pure do
    n <- Bench.opaque n0
    ord <- Bench.opaque ord0
    pure (loop 0 n ord 0)
