package com.hlt.user.service;


import com.hlt.user.model.dto.request.UpdateUserRequest;
import com.hlt.user.model.dto.response.FindUserResponse;
import com.hlt.user.model.dto.response.GetMeResponse;
import com.hlt.user.model.mapper.UserMapper;
import com.hlt.user.repository.UserRepository;
import org.springframework.http.HttpStatus;
import org.springframework.stereotype.Service;
import org.springframework.web.server.ResponseStatusException;
import reactor.core.publisher.Mono;

import java.util.List;
import java.util.UUID;

@Service
public class UserService {

    private static final String PROFILE_NOT_FOUND = "Профиль не найден";
    private static final int SEARCH_LIMIT = 20;
    private static final String SEARCH_QUERY_REQUIRED = "Введите имя пользователя";

    private final UserRepository userRepository;

    public UserService(UserRepository userRepository) {
        this.userRepository = userRepository;
    }

    public Mono<Void> createProfile(UUID id, String username, String email) {
        return userRepository.createProfile(id, username, email);
    }

    public Mono<GetMeResponse> getMe(UUID userId) {
        return userRepository.findById(userId)
                .map(UserMapper::toGetUserResponse);
    }

    public Mono<GetMeResponse> updateMe(UUID userId, UpdateUserRequest request) {
        return userRepository.patchProfile(userId, request.firstname(), request.lastname(), request.bio(), request.avatar())
                .switchIfEmpty(Mono.error(new ResponseStatusException(HttpStatus.NOT_FOUND, PROFILE_NOT_FOUND)))
                .map(UserMapper::toGetUserResponse);
                

    }

    public Mono<List<FindUserResponse>> searchUsers(String query) {
        String search = query.strip();

        if (search.isEmpty()) {
            return Mono.error(new ResponseStatusException(
                    HttpStatus.BAD_REQUEST, SEARCH_QUERY_REQUIRED));
        }

        return userRepository.searchByUsername(search, SEARCH_LIMIT)
                .map(UserMapper::toFindUserResponse)
                .collectList();
    }

}
