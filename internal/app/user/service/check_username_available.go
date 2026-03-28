package service

func (s *UserServiceImpl) CheckUsernameAvailable(username string) (bool, error) {
	return s.UserRepository.CheckUsernameAvailable(username)
}
