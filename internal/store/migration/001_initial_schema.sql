
-- ==========================================
-- 1. EVENTS TABLE
-- ==========================================

CREATE TABLE events (
                        id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

                        event_type VARCHAR(255) NOT NULL,

                        payload JSONB NOT NULL,

                        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);


-- ==========================================
-- 2. ENDPOINTS TABLE
-- ==========================================

CREATE TABLE endpoints (
                           id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

                           url TEXT NOT NULL,

                           secret TEXT NOT NULL,

                           is_active BOOLEAN NOT NULL DEFAULT TRUE,

                           created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);


-- ==========================================
-- 3. DELIVERIES TABLE
-- ==========================================

CREATE TABLE deliveries (
                            id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

                            event_id UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,

                            endpoint_id UUID NOT NULL REFERENCES endpoints(id) ON DELETE CASCADE,

                            status VARCHAR(30) NOT NULL DEFAULT 'PENDING',

                            attempts INT NOT NULL DEFAULT 0 CHECK (attempts >= 0 AND attempts <= 5),

                            next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

                            locked_until TIMESTAMPTZ,

                            created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
