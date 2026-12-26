from base import Base


class Sub(Base):
    # hello calls the hello of Base on super. The call resolves only in the
    # conformance retry, which walks the supertypes of Sub.
    def hello(self):
        return super().hello()
