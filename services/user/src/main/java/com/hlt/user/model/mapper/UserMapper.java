package com.hlt.user.model.mapper;

import com.hlt.user.model.dto.response.FindUserResponse;
import com.hlt.user.model.dto.response.GetMeResponse;
import com.hlt.user.model.entity.Users;

public class UserMapper {

    public static GetMeResponse toGetUserResponse(Users users) {
        return new GetMeResponse(
                users.getUsername(),
                users.getEmail(),
                users.getFirstname(),
                users.getLastname(),
                users.getAvatar(),
                users.getBio()
        );
    }

    public static FindUserResponse toFindUserResponse(Users user) {
        String firstname = user.getFirstname();
        String lastname = user.getLastname();
        String displayName = (firstname == null ? "" : firstname.strip())
                + " "
                + (lastname == null ? "" : lastname.strip());
        displayName = displayName.strip();

        return new FindUserResponse(
                user.getId(),
                user.getUsername(),
                displayName.isEmpty() ? user.getUsername() : displayName,
                user.getAvatar(),
                user.getBio()
        );
    }

}
