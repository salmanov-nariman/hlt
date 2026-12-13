package com.hlt.user.model.dto.response;

import java.util.UUID;

public record FindUserResponse(
        UUID id,
        String username,
        String displayName,
        String avatarUrl,
        String bio
) {
}
