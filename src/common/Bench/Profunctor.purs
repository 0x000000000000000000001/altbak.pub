module Bench.Profunctor
  ( class Profunctor
  , dimap
  , class Strong
  , first
  , class Choice
  , left
  , right
  , class Wander
  , wander
  , Const(..)
  , Forget(..)
  , Star(..)
  , First(..)
  , AdditiveInt(..)
  ) where

import Prelude

import Data.Either (Either(..), either)
import Data.Identity (Identity(..))
import Data.Maybe (Maybe(..))
import Data.Newtype (unwrap)
import Data.Tuple (Tuple(..))

-- Standalone profunctor hierarchy (mirrors purescript-profunctor / purescript-profunctor-lenses).

class Profunctor p where
  dimap :: forall a b c d. (a -> b) -> (c -> d) -> p b c -> p a d

class Profunctor p <= Strong p where
  first :: forall a b c. p a b -> p (Tuple a c) (Tuple b c)

class Profunctor p <= Choice p where
  left :: forall a b c. p a b -> p (Either a c) (Either b c)
  right :: forall a b c. p b c -> p (Either a b) (Either a c)

class (Strong p, Choice p) <= Wander p where
  wander :: forall s t a b. (forall f. Applicative f => (a -> f b) -> s -> f t) -> p a b -> p s t

newtype Const a b = Const a

instance functorConst :: Functor (Const a) where
  map _ (Const a) = Const a

instance applyConst :: Semigroup a => Apply (Const a) where
  apply (Const a) (Const b) = Const (a <> b)

instance applicativeConst :: Monoid a => Applicative (Const a) where
  pure _ = Const mempty

newtype Forget r a b = Forget (a -> r)

instance profunctorForget :: Profunctor (Forget r) where
  dimap f _ (Forget g) = Forget (g <<< f)

instance strongForget :: Strong (Forget r) where
  first (Forget g) = Forget (\(Tuple a _) -> g a)

instance choiceForget :: Monoid r => Choice (Forget r) where
  left (Forget g) = Forget (either g (const mempty))
  right (Forget g) = Forget (either (const mempty) g)

instance wanderForget :: Monoid r => Wander (Forget r) where
  wander f (Forget g) = Forget \s -> case f (\a -> Const (g a)) s of
    Const r -> r

newtype Star f a b = Star (a -> f b)

instance profunctorStar :: Functor f => Profunctor (Star f) where
  dimap f g (Star h) = Star (map g <<< h <<< f)

instance strongStar :: Functor f => Strong (Star f) where
  first (Star h) = Star (\(Tuple a c) -> map (\b -> Tuple b c) (h a))

instance choiceStar :: Applicative f => Choice (Star f) where
  left (Star h) = Star (either (map Left <<< h) (pure <<< Right))
  right (Star h) = Star (either (pure <<< Left) (map Right <<< h))

instance wanderStar :: Applicative f => Wander (Star f) where
  wander f (Star g) = Star (f g)

instance profunctorFn :: Profunctor (->) where
  dimap f g h = g <<< h <<< f

instance strongFn :: Strong (->) where
  first f (Tuple a c) = Tuple (f a) c

instance choiceFn :: Choice (->) where
  left f = either (Left <<< f) Right
  right f = either Left (Right <<< f)

instance wanderFn :: Wander (->) where
  wander f g = unwrap <<< f (Identity <<< g)

newtype First a = First (Maybe a)

instance semigroupFirst :: Semigroup (First a) where
  append (First (Just a)) _ = First (Just a)
  append _ b = b

instance monoidFirst :: Monoid (First a) where
  mempty = First Nothing

newtype AdditiveInt = AdditiveInt Int

instance semigroupAdditiveInt :: Semigroup AdditiveInt where
  append (AdditiveInt a) (AdditiveInt b) = AdditiveInt (a + b)

instance monoidAdditiveInt :: Monoid AdditiveInt where
  mempty = AdditiveInt 0
