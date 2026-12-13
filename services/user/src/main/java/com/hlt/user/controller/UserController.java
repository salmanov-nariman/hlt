package com.hlt.user.controller;


import com.hlt.user.model.dto.request.UpdateUserRequest;
import com.hlt.user.model.dto.response.FindUserResponse;
import com.hlt.user.model.dto.response.GetMeResponse;
import com.hlt.user.service.UserService;
import org.springframework.web.bind.annotation.*;
import reactor.core.publisher.Mono;

import java.util.List;
import java.util.UUID;

@RestController
@RequestMapping("/api/user")
public class UserController {

    private final UserService userService;

    public UserController(UserService userService) {
        this.userService = userService;
    }

    @GetMapping("/me")
    public Mono<GetMeResponse> getMe(@RequestHeader(value = "X-User-Id") UUID userId) {
        return userService.getMe(userId);
    }

    @PatchMapping("/me")
    public Mono<GetMeResponse> updateMe(@RequestHeader(value = "X-User-Id") UUID userId, @RequestBody UpdateUserRequest request) {
        return userService.updateMe(userId, request);
    }

    @GetMapping("/searchUser")
    public Mono<List<FindUserResponse>> searchUsers(@RequestParam("q") String query) {
        return userService.searchUsers(query);
    }

}
