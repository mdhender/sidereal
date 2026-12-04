export type Role = 'admin' | 'game_master' | 'player';

export type GameStatus = 'active' | 'archived';

export type GameRole = 'game_master' | 'player';

export type User = {
    id: number;
    name: string;
    email: string;
    role: Role;
    email_verified_at: string | null;
    created_at: string;
    updated_at: string;
};

export type Invitation = {
    id: number;
    email: string;
    role: Role;
    invited_by: number;
    expires_at: string;
    accepted_at: string | null;
    created_at: string;
    updated_at: string;
    inviter?: User;
};

export type Game = {
    id: number;
    name: string;
    description: string | null;
    status: GameStatus;
    created_by: number;
    created_at: string;
    updated_at: string;
    creator?: User;
};

export type GameMember = {
    id: number;
    game_id: number;
    user_id: number;
    role: GameRole;
    created_at: string;
    updated_at: string;
    user?: User;
};

export type AuthProps = {
    user: User | null;
    impersonating: boolean;
    impersonator: User | null;
    can: {
        manageApp: boolean;
        createGames: boolean;
    };
};

export type SharedProps = {
    name: string;
    status?: string | null;
    auth: AuthProps;
};

export function formatRole(role: Role | GameRole): string {
    switch (role) {
        case 'admin':
            return 'Administrator';
        case 'game_master':
            return 'Game Master';
        case 'player':
            return 'Player';
    }
}
